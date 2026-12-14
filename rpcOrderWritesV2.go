package shared

import (
	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// Order calls of plugin API v2 that match the external API: delete, PDF and
// HTML, status change, new statuses and shipment fulfillment.
// Served only by hosts that expose v2 (v2.VersionedAPI); others answer
// v2.ErrUnsupported.

type DeleteOrderV2Request struct {
	Context RequestContext
	OrderId uint
}
type DeleteOrderV2Response struct {
	Error error
}

func (m *apiRPCServer) DeleteOrderV2(req DeleteOrderV2Request, resp *DeleteOrderV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Orders().DeleteOrder(req.Context, req.OrderId)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcOrdersV2API) DeleteOrder(context RequestContext, orderId uint) error {
	var reply DeleteOrderV2Response
	if err := a.api.client.Call("Plugin.DeleteOrderV2", DeleteOrderV2Request{Context: context, OrderId: orderId}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type GetOrderPdfV2Request struct {
	Context RequestContext
	OrderId uint
	Request v2.OrderDocumentRequest
}
type GetOrderPdfV2Response struct {
	Pdf   []byte
	Error error
}

func (m *apiRPCServer) GetOrderPdfV2(req GetOrderPdfV2Request, resp *GetOrderPdfV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Orders().GetOrderPdf(req.Context, req.OrderId, req.Request)
	resp.Pdf = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcOrdersV2API) GetOrderPdf(context RequestContext, orderId uint, request v2.OrderDocumentRequest) ([]byte, error) {
	var reply GetOrderPdfV2Response
	if err := a.api.client.Call("Plugin.GetOrderPdfV2", GetOrderPdfV2Request{Context: context, OrderId: orderId, Request: request}, &reply); err != nil {
		return nil, err
	}
	return reply.Pdf, reply.Error
}

type GetOrderHtmlV2Request struct {
	Context RequestContext
	OrderId uint
	Request v2.OrderDocumentRequest
}
type GetOrderHtmlV2Response struct {
	Html  string
	Error error
}

func (m *apiRPCServer) GetOrderHtmlV2(req GetOrderHtmlV2Request, resp *GetOrderHtmlV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Orders().GetOrderHtml(req.Context, req.OrderId, req.Request)
	resp.Html = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcOrdersV2API) GetOrderHtml(context RequestContext, orderId uint, request v2.OrderDocumentRequest) (string, error) {
	var reply GetOrderHtmlV2Response
	if err := a.api.client.Call("Plugin.GetOrderHtmlV2", GetOrderHtmlV2Request{Context: context, OrderId: orderId, Request: request}, &reply); err != nil {
		return "", err
	}
	return reply.Html, reply.Error
}

type ChangeOrderStatusV2Request struct {
	Context RequestContext
	OrderId uint
	Request v2.OrderStatusChangeRequest
}
type ChangeOrderStatusV2Response struct {
	OrderStatus v2.OrderStatusDetail
	Error       error
}

func (m *apiRPCServer) ChangeOrderStatusV2(req ChangeOrderStatusV2Request, resp *ChangeOrderStatusV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Orders().ChangeOrderStatus(req.Context, req.OrderId, req.Request)
	resp.OrderStatus = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcOrdersV2API) ChangeOrderStatus(context RequestContext, orderId uint, request v2.OrderStatusChangeRequest) (v2.OrderStatusDetail, error) {
	var reply ChangeOrderStatusV2Response
	if err := a.api.client.Call("Plugin.ChangeOrderStatusV2", ChangeOrderStatusV2Request{Context: context, OrderId: orderId, Request: request}, &reply); err != nil {
		return v2.OrderStatusDetail{}, err
	}
	return reply.OrderStatus, reply.Error
}

type CreateOrderStatusV2Request struct {
	Context     RequestContext
	Request     v2.OrderStatusCreateRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type CreateOrderStatusV2Response struct {
	OrderStatus v2.OrderStatusDetail
	Error       error
}

func (m *apiRPCServer) CreateOrderStatusV2(req CreateOrderStatusV2Request, resp *CreateOrderStatusV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Orders().CreateOrderStatus(req.Context, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.OrderStatus = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcOrdersV2API) CreateOrderStatus(context RequestContext, request v2.OrderStatusCreateRequest) (v2.OrderStatusDetail, error) {
	var reply CreateOrderStatusV2Response
	if err := a.api.client.Call("Plugin.CreateOrderStatusV2", CreateOrderStatusV2Request{Context: context, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return v2.OrderStatusDetail{}, err
	}
	return reply.OrderStatus, reply.Error
}

type PatchOrderShipmentV2Request struct {
	Context     RequestContext
	OrderId     uint
	ShipmentId  uint
	Request     v2.OrderShipmentPatchRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type PatchOrderShipmentV2Response struct {
	Error error
}

func (m *apiRPCServer) PatchOrderShipmentV2(req PatchOrderShipmentV2Request, resp *PatchOrderShipmentV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Orders().PatchOrderShipment(req.Context, req.OrderId, req.ShipmentId, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.Error = encodableError(err)
	return nil
}

func (a rpcOrdersV2API) PatchOrderShipment(context RequestContext, orderId uint, shipmentId uint, request v2.OrderShipmentPatchRequest) error {
	var reply PatchOrderShipmentV2Response
	if err := a.api.client.Call("Plugin.PatchOrderShipmentV2", PatchOrderShipmentV2Request{Context: context, OrderId: orderId, ShipmentId: shipmentId, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return err
	}
	return reply.Error
}
