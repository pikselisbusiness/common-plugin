package pluginsocket

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	shared "github.com/pikselisbusiness/common-plugin"
)

// Router is the plugin's route table (*shared.InnerRouter).
type Router interface {
	HandleRoute(routeType, url string, rc shared.RouteContext) shared.RouteResponseRouter
}

// RouteCall is one in-process call of a plugin route. Url is the route
// template (/plugin/x/items/:itemId); Params fill its :names.
type RouteCall struct {
	Method string
	Url    string
	Params map[string]string
	Query  url.Values
	// Body is sent as JSON when not nil.
	Body any
}

// CallRoute runs a plugin route in process as the caller, so an MCP tool
// gets the validation and results of the screen that uses the route.
//
// The call does not pass the host's route check (GetRoutes RequiredRight):
// check the right the route needs (Identity.Allowed, Identity.MayChange)
// before calling it.
func CallRoute(ctx context.Context, router Router, caller Identity, call RouteCall) (shared.RouteResponseRouter, error) {
	var body []byte
	if call.Body != nil {
		var err error
		if body, err = json.Marshal(call.Body); err != nil {
			return shared.RouteResponseRouter{}, err
		}
	}
	request, err := http.NewRequestWithContext(ctx, call.Method, call.Url, bytes.NewReader(body))
	if err != nil {
		return shared.RouteResponseRouter{}, err
	}
	request.Header.Set(shared.HeaderContentType, shared.MIMEApplicationJSON)
	routeContext := shared.RouteContext{
		Request:           request,
		RequestBody:       body,
		QueryParams:       call.Query,
		RequestContext:    caller.Context,
		ModulePermissions: caller.Permissions,
	}
	if routeContext.QueryParams == nil {
		routeContext.QueryParams = url.Values{}
	}
	for name, value := range call.Params {
		routeContext.ParamNames = append(routeContext.ParamNames, name)
		routeContext.ParamValues = append(routeContext.ParamValues, value)
	}
	routeContext.RequestContext.AccessedMethod = call.Method
	routeContext.RequestContext.AccessedPath = call.Url
	return router.HandleRoute(call.Method, call.Url, routeContext), nil
}
