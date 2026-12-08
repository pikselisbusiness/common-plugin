// Package pluginsocket serves a plugin's own HTTP surface on the host's plugin
// socket: the MCP endpoint that Pikselis MCP publishes (manifest "mcp"), or a
// whole app such as the wiki.
//
// Plugin RPC routes are one buffered round trip, so a plugin that needs a
// stream (MCP, WebSocket) sets backend.websocket in its manifest. The host
// then passes a unix socket (PLUGIN_HOST_SOCKET) and a per-process secret
// (PLUGIN_HOST_SECRET), authenticates each caller itself, strips any
// Plugin-Host-* headers the client sent and proxies the request with its own
// identity headers. The headers are trusted only when Plugin-Host-Secret
// matches.
//
// The host admits only callers with the plugin's read right; which right a
// request needs beyond that is the plugin's decision (Identity.Allowed,
// Identity.MayChange). An MCP tool calls the plugin's services as its route
// controllers do, and checks the right those routes require.
package pluginsocket

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	shared "github.com/pikselisbusiness/common-plugin"
)

// Environment the host sets for a plugin with backend.websocket.
const (
	EnvSocket = "PLUGIN_HOST_SOCKET"
	EnvSecret = "PLUGIN_HOST_SECRET"
)

// Headers the host sets on every proxied request.
const (
	HeaderSecret         = "Plugin-Host-Secret"
	HeaderUserId         = "Plugin-Host-User-Id"
	HeaderOrganizationId = "Plugin-Host-Organization-Id"
	HeaderUserName       = "Plugin-Host-User-Name"
	HeaderFirstName      = "Plugin-Host-User-First-Name"
	HeaderLastName       = "Plugin-Host-User-Last-Name"
	HeaderUserEmail      = "Plugin-Host-User-Email"
	HeaderUserLanguage   = "Plugin-Host-User-Language"
	HeaderUserIp         = "Plugin-Host-User-Ip"
	HeaderSystemUser     = "Plugin-Host-System-User"
	// HeaderPermissions is the JSON list of the user's rights on the plugin.
	HeaderPermissions = "Plugin-Host-Permissions"
	// HeaderTokenWrite is "false" for a personal access token without
	// plugins:write (a read-only MCP connector); absent otherwise.
	HeaderTokenWrite      = "Plugin-Host-Token-Write"
	HeaderForwardedPrefix = "Plugin-Host-Forwarded-Prefix"
	// HeaderAppUrl is the organization's ERP origin, for links in answers.
	HeaderAppUrl = "Plugin-Host-App-Url"
)

// Identity is the caller of one proxied request.
type Identity struct {
	Context     shared.RequestContext
	Permissions []shared.ModuleRightPermission
	// TokenMayWrite is false for a read-only access token, whatever the
	// user's rights.
	TokenMayWrite   bool
	AppUrl          string
	ForwardedPrefix string
}

// Allowed tells whether the caller is the system user or holds one of the
// rights.
func (i Identity) Allowed(rights ...shared.ModuleValue) bool {
	if i.Context.IsSystemUser {
		return true
	}
	for _, permission := range i.Permissions {
		if !permission.IsAllowed {
			continue
		}
		for _, right := range rights {
			if permission.Value == right {
				return true
			}
		}
	}
	return false
}

// MayChange tells whether the caller may make a change that needs one of the
// rights: the right and a token that may write.
func (i Identity) MayChange(rights ...shared.ModuleValue) bool {
	return i.TokenMayWrite && i.Allowed(rights...)
}

// refusal is a refused request: the HTTP status and a message.
type refusal struct {
	Status  int
	Message string
}

func (e *refusal) Error() string { return fmt.Sprintf("%d %s", e.Status, e.Message) }

func headerText(r *http.Request, name string) string {
	value := r.Header.Get(name)
	if decoded, err := url.QueryUnescape(value); err == nil {
		value = decoded
	}
	return strings.TrimSpace(value)
}

// verify checks that the request came through the host (the secret) for the
// plugin's organization.
func verify(r *http.Request, organizationId uint, secret string) *refusal {
	got := r.Header.Get(HeaderSecret)
	if secret == "" || subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
		return &refusal{http.StatusUnauthorized, "unauthorized"}
	}
	organization, err := strconv.ParseUint(r.Header.Get(HeaderOrganizationId), 10, 64)
	if err != nil || uint(organization) != organizationId {
		return &refusal{http.StatusForbidden, "wrong organization"}
	}
	return nil
}

// readHeaders reads the identity headers; read checks the secret first.
func readHeaders(r *http.Request, organizationId uint) (Identity, *refusal) {
	userId, err := strconv.ParseUint(r.Header.Get(HeaderUserId), 10, 64)
	if err != nil || userId == 0 {
		return Identity{}, &refusal{http.StatusUnauthorized, "unauthorized"}
	}
	system, _ := strconv.ParseBool(r.Header.Get(HeaderSystemUser))
	var permissions []shared.ModuleRightPermission
	if raw := r.Header.Get(HeaderPermissions); raw != "" {
		if err := json.Unmarshal([]byte(raw), &permissions); err != nil {
			return Identity{}, &refusal{http.StatusForbidden, "invalid permissions"}
		}
	}
	return Identity{
		Context: shared.RequestContext{
			UserId:         uint(userId),
			OrganizationId: organizationId,
			UserName:       headerText(r, HeaderUserName),
			UserFirstName:  headerText(r, HeaderFirstName),
			UserLastName:   headerText(r, HeaderLastName),
			UserEmail:      headerText(r, HeaderUserEmail),
			UserLanguage:   headerText(r, HeaderUserLanguage),
			UserIp:         headerText(r, HeaderUserIp),
			IsSystemUser:   system,
		},
		Permissions:     permissions,
		TokenMayWrite:   r.Header.Get(HeaderTokenWrite) != "false",
		AppUrl:          strings.TrimRight(r.Header.Get(HeaderAppUrl), "/"),
		ForwardedPrefix: r.Header.Get(HeaderForwardedPrefix),
	}, nil
}

// read verifies the request (verify) and reads the caller (readHeaders).
func read(r *http.Request, organizationId uint, secret string) (Identity, *refusal) {
	if err := verify(r, organizationId, secret); err != nil {
		return Identity{}, err
	}
	return readHeaders(r, organizationId)
}

type identityKey struct{}

// withIdentity stores the caller in ctx.
func withIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, identity)
}

// FromContext returns the caller Middleware stored.
func FromContext(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(identityKey{}).(Identity)
	return identity, ok
}

// Options of Middleware and Serve.
type Options struct {
	OrganizationId uint
	// Rights: a caller needs one of them (or to be the system user); empty
	// admits every caller the host let through (it requires read).
	Rights []shared.ModuleValue
	// Denied is the message for a caller without Rights.
	Denied string
}

func writeError(w http.ResponseWriter, err *refusal) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.Status)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": err.Message})
}

// Middleware admits requests that read accepts and that hold one of
// options.Rights, and stores the caller in the request context.
func Middleware(options Options, secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, err := read(r, options.OrganizationId, secret)
		if err != nil {
			writeError(w, err)
			return
		}
		if len(options.Rights) > 0 && !identity.Allowed(options.Rights...) {
			message := options.Denied
			if message == "" {
				message = "insufficient permissions"
			}
			writeError(w, &refusal{http.StatusForbidden, message})
			return
		}
		next.ServeHTTP(w, r.WithContext(withIdentity(r.Context(), identity)))
	})
}

// Listen listens on the socket path, removing a stale socket from a previous
// process; only the plugin's user may connect (0600).
func Listen(path string) (net.Listener, error) {
	_ = os.Remove(path)
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", path, err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		listener.Close()
		return nil, err
	}
	return listener, nil
}

// ErrNoSecret: the host set the socket but not its secret.
var ErrNoSecret = errors.New(EnvSecret + " is not set")

// Serve serves handler behind Middleware on the host's socket. It answers
// nil, nil when the host has no plugin socket (EnvSocket unset): the plugin
// then works without its socket surface.
func Serve(options Options, handler http.Handler) (*http.Server, error) {
	path := strings.TrimSpace(os.Getenv(EnvSocket))
	if path == "" {
		return nil, nil
	}
	secret := os.Getenv(EnvSecret)
	if secret == "" {
		return nil, ErrNoSecret
	}
	listener, err := Listen(path)
	if err != nil {
		return nil, err
	}
	server := &http.Server{Handler: Middleware(options, secret, handler), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = server.Serve(listener) }()
	return server, nil
}

// Stop shuts the server down (nil is a no-op).
func Stop(server *http.Server) {
	if server == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}
