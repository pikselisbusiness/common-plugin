package shared

import (
	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// Product media writes of plugin API v2, matching the external API.
// Served only by hosts that expose v2 (v2.VersionedAPI); others answer
// v2.ErrUnsupported.

type AddProductMediaV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductMediaUploadRequest
}
type AddProductMediaV2Response struct {
	Results []v2.ProductMediaUploadResult
	Error   error
}

func (m *apiRPCServer) AddProductMediaV2(req AddProductMediaV2Request, resp *AddProductMediaV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	results, err := impl.V2().Products().AddProductMedia(req.Context, req.ProductId, req.Request)
	resp.Results = results
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) AddProductMedia(context RequestContext, productId uint, request v2.ProductMediaUploadRequest) ([]v2.ProductMediaUploadResult, error) {
	var reply AddProductMediaV2Response
	if err := a.api.client.Call("Plugin.AddProductMediaV2", AddProductMediaV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return nil, err
	}
	return reply.Results, reply.Error
}

type DeleteProductMediaV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductMediaDeleteRequest
}
type DeleteProductMediaV2Response struct {
	Error error
}

func (m *apiRPCServer) DeleteProductMediaV2(req DeleteProductMediaV2Request, resp *DeleteProductMediaV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	resp.Error = encodableError(impl.V2().Products().DeleteProductMedia(req.Context, req.ProductId, req.Request))
	return nil
}

func (a rpcProductsV2API) DeleteProductMedia(context RequestContext, productId uint, request v2.ProductMediaDeleteRequest) error {
	var reply DeleteProductMediaV2Response
	if err := a.api.client.Call("Plugin.DeleteProductMediaV2", DeleteProductMediaV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type ReorderProductMediaV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductMediaReorderRequest
}
type ReorderProductMediaV2Response struct {
	Error error
}

func (m *apiRPCServer) ReorderProductMediaV2(req ReorderProductMediaV2Request, resp *ReorderProductMediaV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	resp.Error = encodableError(impl.V2().Products().ReorderProductMedia(req.Context, req.ProductId, req.Request))
	return nil
}

func (a rpcProductsV2API) ReorderProductMedia(context RequestContext, productId uint, request v2.ProductMediaReorderRequest) error {
	var reply ReorderProductMediaV2Response
	if err := a.api.client.Call("Plugin.ReorderProductMediaV2", ReorderProductMediaV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}
