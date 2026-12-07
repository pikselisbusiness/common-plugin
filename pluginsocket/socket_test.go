package pluginsocket

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	shared "github.com/pikselisbusiness/common-plugin"
)

const testSecret = "s3cret"

func proxied(permissions string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set(HeaderSecret, testSecret)
	r.Header.Set(HeaderOrganizationId, "1")
	r.Header.Set(HeaderUserId, "5")
	r.Header.Set(HeaderUserName, "Jonas%20Jonaitis")
	r.Header.Set(HeaderAppUrl, "https://erp.example/")
	r.Header.Set(HeaderPermissions, permissions)
	return r
}

const readOnly = `[{"value":"read","isAllowed":true},{"value":"update","isAllowed":false}]`
const readWrite = `[{"value":"read","isAllowed":true},{"value":"update","isAllowed":true}]`

func TestRead(t *testing.T) {
	identity, err := Read(proxied(readWrite), 1, testSecret)
	if err != nil {
		t.Fatal(err)
	}
	if identity.Context.UserId != 5 || identity.Context.OrganizationId != 1 || identity.Context.UserName != "Jonas Jonaitis" {
		t.Errorf("context: %+v", identity.Context)
	}
	if identity.AppUrl != "https://erp.example" || !identity.TokenMayWrite {
		t.Errorf("identity: %+v", identity)
	}
}

func TestReadRefuses(t *testing.T) {
	wrongSecret := proxied(readWrite)
	wrongSecret.Header.Set(HeaderSecret, "other")
	noUser := proxied(readWrite)
	noUser.Header.Del(HeaderUserId)
	badPermissions := proxied("not json")

	cases := map[string]struct {
		request *http.Request
		org     uint
		secret  string
		status  int
	}{
		"wrong secret":       {wrongSecret, 1, testSecret, http.StatusUnauthorized},
		"no secret set":      {proxied(readWrite), 1, "", http.StatusUnauthorized},
		"other organization": {proxied(readWrite), 2, testSecret, http.StatusForbidden},
		"no user":            {noUser, 1, testSecret, http.StatusUnauthorized},
		"bad permissions":    {badPermissions, 1, testSecret, http.StatusForbidden},
	}
	for name, c := range cases {
		if _, err := Read(c.request, c.org, c.secret); err == nil || err.Status != c.status {
			t.Errorf("%s: want %d, got %v", name, c.status, err)
		}
	}
}

func TestRights(t *testing.T) {
	reader, _ := Read(proxied(readOnly), 1, testSecret)
	writer, _ := Read(proxied(readWrite), 1, testSecret)
	readOnlyTokenRequest := proxied(readWrite)
	readOnlyTokenRequest.Header.Set(HeaderTokenWrite, "false")
	readOnlyToken, _ := Read(readOnlyTokenRequest, 1, testSecret)
	system := Identity{Context: shared.RequestContext{IsSystemUser: true}, TokenMayWrite: true}

	if !reader.Allowed(shared.ModuleValueRead) || reader.MayChange(shared.ModuleValueUpdate) {
		t.Error("reader: read only")
	}
	if !writer.MayChange(shared.ModuleValueUpdate) {
		t.Error("writer may change")
	}
	if readOnlyToken.MayChange(shared.ModuleValueUpdate) || !readOnlyToken.Allowed(shared.ModuleValueUpdate) {
		t.Error("a read-only token keeps the right but may not change")
	}
	if !system.MayChange(shared.ModuleValueAll) {
		t.Error("system user may change")
	}
}

func TestMiddleware(t *testing.T) {
	var seen Identity
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = FromContext(r.Context())
	})
	handler := Middleware(Options{OrganizationId: 1, Rights: []shared.ModuleValue{shared.ModuleValueUpdate}, Denied: "no right"}, testSecret, next)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, proxied(readOnly))
	if recorder.Code != http.StatusForbidden || seen.Context.UserId != 0 {
		t.Errorf("without the right: %d", recorder.Code)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, proxied(readWrite))
	if recorder.Code != http.StatusOK || seen.Context.UserId != 5 {
		t.Errorf("with the right: %d, %+v", recorder.Code, seen)
	}
}

func TestServe(t *testing.T) {
	t.Setenv(EnvSocket, "")
	if server, err := Serve(Options{OrganizationId: 1}, http.NotFoundHandler()); server != nil || err != nil {
		t.Fatalf("without a socket: %v %v", server, err)
	}

	directory, err := os.MkdirTemp("", "ps") // short: unix socket paths are limited
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(directory) })
	path := filepath.Join(directory, "s")
	t.Setenv(EnvSocket, path)
	t.Setenv(EnvSecret, "")
	if _, err := Serve(Options{OrganizationId: 1}, http.NotFoundHandler()); err != ErrNoSecret {
		t.Fatalf("without a secret: %v", err)
	}

	t.Setenv(EnvSecret, testSecret)
	server, err := Serve(Options{OrganizationId: 1}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer Stop(server)
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("socket mode: %v %v", info, err)
	}
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}}}
	request := proxied(readOnly)
	request.RequestURI = ""
	request.URL.Scheme, request.URL.Host = "http", "plugin"
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if text, _ := io.ReadAll(response.Body); response.StatusCode != http.StatusOK || string(text) != "ok" {
		t.Errorf("served %d %q", response.StatusCode, text)
	}
}

type recordingRouter struct{ got shared.RouteContext }

func (r *recordingRouter) HandleRoute(method, url string, rc shared.RouteContext) shared.RouteResponseRouter {
	r.got = rc
	return shared.ToJSON(http.StatusOK, map[string]any{"method": method, "url": url})
}

func TestCallRoute(t *testing.T) {
	router := &recordingRouter{}
	caller, _ := Read(proxied(readWrite), 1, testSecret)
	response, err := CallRoute(context.Background(), router, caller, RouteCall{
		Method: http.MethodPut, Url: "/plugin/x/items/:itemId", Params: map[string]string{"itemId": "7"}, Body: map[string]any{"name": "a"},
	})
	if err != nil || response.Status != http.StatusOK {
		t.Fatalf("%v %d", err, response.Status)
	}
	got := router.got
	if got.Param("itemId") != "7" || string(got.RequestBody) != `{"name":"a"}` || got.RequestContext.UserId != 5 {
		t.Errorf("route context: %+v", got)
	}
	if got.RequestContext.AccessedMethod != http.MethodPut || !got.GetModuleAllowed(shared.ModuleValueUpdate) || got.QueryParams == nil {
		t.Errorf("route context: %+v", got.RequestContext)
	}
}
