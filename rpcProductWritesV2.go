package shared

import (
	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// Product calls of plugin API v2 that match the external API: delete,
// variations, feature values, price rules and tiers, and charges.
// Served only by hosts that expose v2 (v2.VersionedAPI); others answer
// v2.ErrUnsupported.

type DeleteProductV2Request struct {
	Context   RequestContext
	ProductId uint
}
type DeleteProductV2Response struct {
	Error error
}

func (m *apiRPCServer) DeleteProductV2(req DeleteProductV2Request, resp *DeleteProductV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().DeleteProduct(req.Context, req.ProductId)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) DeleteProduct(context RequestContext, productId uint) error {
	var reply DeleteProductV2Response
	if err := a.api.client.Call("Plugin.DeleteProductV2", DeleteProductV2Request{Context: context, ProductId: productId}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type GetProductVariationsV2Request struct {
	Context   RequestContext
	ProductId uint
}
type GetProductVariationsV2Response struct {
	Variations v2.ProductVariationsResponse
	Error      error
}

func (m *apiRPCServer) GetProductVariationsV2(req GetProductVariationsV2Request, resp *GetProductVariationsV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().GetProductVariations(req.Context, req.ProductId)
	resp.Variations = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) GetProductVariations(context RequestContext, productId uint) (v2.ProductVariationsResponse, error) {
	var reply GetProductVariationsV2Response
	if err := a.api.client.Call("Plugin.GetProductVariationsV2", GetProductVariationsV2Request{Context: context, ProductId: productId}, &reply); err != nil {
		return v2.ProductVariationsResponse{}, err
	}
	return reply.Variations, reply.Error
}

type UpdateProductVariationV2Request struct {
	Context     RequestContext
	ProductId   uint
	Request     v2.ProductVariationUpdateRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type UpdateProductVariationV2Response struct {
	Error error
}

func (m *apiRPCServer) UpdateProductVariationV2(req UpdateProductVariationV2Request, resp *UpdateProductVariationV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().UpdateProductVariation(req.Context, req.ProductId, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) UpdateProductVariation(context RequestContext, productId uint, request v2.ProductVariationUpdateRequest) error {
	var reply UpdateProductVariationV2Response
	if err := a.api.client.Call("Plugin.UpdateProductVariationV2", UpdateProductVariationV2Request{Context: context, ProductId: productId, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type GenerateProductVariationsV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductVariationsGenerateRequest
}
type GenerateProductVariationsV2Response struct {
	Error error
}

func (m *apiRPCServer) GenerateProductVariationsV2(req GenerateProductVariationsV2Request, resp *GenerateProductVariationsV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().GenerateProductVariations(req.Context, req.ProductId, req.Request)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) GenerateProductVariations(context RequestContext, productId uint, request v2.ProductVariationsGenerateRequest) error {
	var reply GenerateProductVariationsV2Response
	if err := a.api.client.Call("Plugin.GenerateProductVariationsV2", GenerateProductVariationsV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type AssignProductVariationsV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductVariationsAssignRequest
}
type AssignProductVariationsV2Response struct {
	Error error
}

func (m *apiRPCServer) AssignProductVariationsV2(req AssignProductVariationsV2Request, resp *AssignProductVariationsV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().AssignProductVariations(req.Context, req.ProductId, req.Request)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) AssignProductVariations(context RequestContext, productId uint, request v2.ProductVariationsAssignRequest) error {
	var reply AssignProductVariationsV2Response
	if err := a.api.client.Call("Plugin.AssignProductVariationsV2", AssignProductVariationsV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type AssignProductFeatureValueV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductFeatureValueAssignRequest
}
type AssignProductFeatureValueV2Response struct {
	AssignmentId uint
	Error        error
}

func (m *apiRPCServer) AssignProductFeatureValueV2(req AssignProductFeatureValueV2Request, resp *AssignProductFeatureValueV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().AssignProductFeatureValue(req.Context, req.ProductId, req.Request)
	resp.AssignmentId = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) AssignProductFeatureValue(context RequestContext, productId uint, request v2.ProductFeatureValueAssignRequest) (uint, error) {
	var reply AssignProductFeatureValueV2Response
	if err := a.api.client.Call("Plugin.AssignProductFeatureValueV2", AssignProductFeatureValueV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return 0, err
	}
	return reply.AssignmentId, reply.Error
}

type RemoveProductFeatureValueV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductFeatureValueAssignRequest
}
type RemoveProductFeatureValueV2Response struct {
	Error error
}

func (m *apiRPCServer) RemoveProductFeatureValueV2(req RemoveProductFeatureValueV2Request, resp *RemoveProductFeatureValueV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().RemoveProductFeatureValue(req.Context, req.ProductId, req.Request)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) RemoveProductFeatureValue(context RequestContext, productId uint, request v2.ProductFeatureValueAssignRequest) error {
	var reply RemoveProductFeatureValueV2Response
	if err := a.api.client.Call("Plugin.RemoveProductFeatureValueV2", RemoveProductFeatureValueV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type RemoveProductFeatureValuesV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductFeatureValuesRemoveRequest
}
type RemoveProductFeatureValuesV2Response struct {
	Removed int64
	Error   error
}

func (m *apiRPCServer) RemoveProductFeatureValuesV2(req RemoveProductFeatureValuesV2Request, resp *RemoveProductFeatureValuesV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().RemoveProductFeatureValues(req.Context, req.ProductId, req.Request)
	resp.Removed = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) RemoveProductFeatureValues(context RequestContext, productId uint, request v2.ProductFeatureValuesRemoveRequest) (int64, error) {
	var reply RemoveProductFeatureValuesV2Response
	if err := a.api.client.Call("Plugin.RemoveProductFeatureValuesV2", RemoveProductFeatureValuesV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return 0, err
	}
	return reply.Removed, reply.Error
}

type GetProductPriceRulesV2Request struct {
	Context   RequestContext
	ProductId uint
	Request   v2.ProductPriceRulesRequest
}
type GetProductPriceRulesV2Response struct {
	PriceRules     v2.ProductPriceRulesResponse
	PriceRulesJSON []byte // PriceRules as JSON; see rpcJSONSidecar.go
	Error          error
}

func (m *apiRPCServer) GetProductPriceRulesV2(req GetProductPriceRulesV2Request, resp *GetProductPriceRulesV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().GetProductPriceRules(req.Context, req.ProductId, req.Request)
	resp.PriceRules = result
	resp.PriceRulesJSON = jsonSidecar(result)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) GetProductPriceRules(context RequestContext, productId uint, request v2.ProductPriceRulesRequest) (v2.ProductPriceRulesResponse, error) {
	var reply GetProductPriceRulesV2Response
	if err := a.api.client.Call("Plugin.GetProductPriceRulesV2", GetProductPriceRulesV2Request{Context: context, ProductId: productId, Request: request}, &reply); err != nil {
		return v2.ProductPriceRulesResponse{}, err
	}
	return fromJSONSidecar(reply.PriceRulesJSON, reply.PriceRules), reply.Error
}

type ReplaceProductPriceRulesV2Request struct {
	Context     RequestContext
	ProductId   uint
	Request     v2.ProductPriceRulesReplaceRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type ReplaceProductPriceRulesV2Response struct {
	PriceRuleIds []uint
	Error        error
}

func (m *apiRPCServer) ReplaceProductPriceRulesV2(req ReplaceProductPriceRulesV2Request, resp *ReplaceProductPriceRulesV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().ReplaceProductPriceRules(req.Context, req.ProductId, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.PriceRuleIds = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) ReplaceProductPriceRules(context RequestContext, productId uint, request v2.ProductPriceRulesReplaceRequest) ([]uint, error) {
	var reply ReplaceProductPriceRulesV2Response
	if err := a.api.client.Call("Plugin.ReplaceProductPriceRulesV2", ReplaceProductPriceRulesV2Request{Context: context, ProductId: productId, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return nil, err
	}
	return reply.PriceRuleIds, reply.Error
}

type GetProductPriceTiersV2Request struct {
	Context     RequestContext
	ProductId   uint
	Request     v2.ProductPriceTiersRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type GetProductPriceTiersV2Response struct {
	PriceTiers v2.ProductPriceTiersResponse
	Error      error
}

func (m *apiRPCServer) GetProductPriceTiersV2(req GetProductPriceTiersV2Request, resp *GetProductPriceTiersV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().GetProductPriceTiers(req.Context, req.ProductId, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.PriceTiers = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) GetProductPriceTiers(context RequestContext, productId uint, request v2.ProductPriceTiersRequest) (v2.ProductPriceTiersResponse, error) {
	var reply GetProductPriceTiersV2Response
	if err := a.api.client.Call("Plugin.GetProductPriceTiersV2", GetProductPriceTiersV2Request{Context: context, ProductId: productId, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return v2.ProductPriceTiersResponse{}, err
	}
	return reply.PriceTiers, reply.Error
}

type GetProductChargesV2Request struct {
	Context   RequestContext
	ProductId uint
}
type GetProductChargesV2Response struct {
	ProductCharges     []v2.ProductCharge
	ProductChargesJSON []byte // ProductCharges as JSON; see rpcJSONSidecar.go
	Error              error
}

func (m *apiRPCServer) GetProductChargesV2(req GetProductChargesV2Request, resp *GetProductChargesV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().GetProductCharges(req.Context, req.ProductId)
	resp.ProductCharges = result
	resp.ProductChargesJSON = jsonSidecar(result)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) GetProductCharges(context RequestContext, productId uint) ([]v2.ProductCharge, error) {
	var reply GetProductChargesV2Response
	if err := a.api.client.Call("Plugin.GetProductChargesV2", GetProductChargesV2Request{Context: context, ProductId: productId}, &reply); err != nil {
		return nil, err
	}
	return fromJSONSidecar(reply.ProductChargesJSON, reply.ProductCharges), reply.Error
}

type GetProductChargesBulkV2Request struct {
	Context     RequestContext
	Request     v2.ProductChargesRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type GetProductChargesBulkV2Response struct {
	Products     []v2.ProductChargesBulkItem
	ProductsJSON []byte // Products as JSON; see rpcJSONSidecar.go
	Error        error
}

func (m *apiRPCServer) GetProductChargesBulkV2(req GetProductChargesBulkV2Request, resp *GetProductChargesBulkV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().GetProductChargesBulk(req.Context, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.Products = result
	resp.ProductsJSON = jsonSidecar(result)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) GetProductChargesBulk(context RequestContext, request v2.ProductChargesRequest) ([]v2.ProductChargesBulkItem, error) {
	var reply GetProductChargesBulkV2Response
	if err := a.api.client.Call("Plugin.GetProductChargesBulkV2", GetProductChargesBulkV2Request{Context: context, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return nil, err
	}
	return fromJSONSidecar(reply.ProductsJSON, reply.Products), reply.Error
}

type CreateProductChargeV2Request struct {
	Context     RequestContext
	ProductId   uint
	Request     v2.ProductChargeCreateRequest
	RequestJSON []byte // Request as JSON; see rpcJSONSidecar.go
}
type CreateProductChargeV2Response struct {
	ProductChargeId uint
	Error           error
}

func (m *apiRPCServer) CreateProductChargeV2(req CreateProductChargeV2Request, resp *CreateProductChargeV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	result, err := impl.V2().Products().CreateProductCharge(req.Context, req.ProductId, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.ProductChargeId = result
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) CreateProductCharge(context RequestContext, productId uint, request v2.ProductChargeCreateRequest) (uint, error) {
	var reply CreateProductChargeV2Response
	if err := a.api.client.Call("Plugin.CreateProductChargeV2", CreateProductChargeV2Request{Context: context, ProductId: productId, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return 0, err
	}
	return reply.ProductChargeId, reply.Error
}

type UpdateProductChargeV2Request struct {
	Context         RequestContext
	ProductChargeId uint
	Request         v2.ProductChargeUpdateRequest
	RequestJSON     []byte // Request as JSON; see rpcJSONSidecar.go
}
type UpdateProductChargeV2Response struct {
	Error error
}

func (m *apiRPCServer) UpdateProductChargeV2(req UpdateProductChargeV2Request, resp *UpdateProductChargeV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().UpdateProductCharge(req.Context, req.ProductChargeId, fromJSONSidecar(req.RequestJSON, req.Request))
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) UpdateProductCharge(context RequestContext, productChargeId uint, request v2.ProductChargeUpdateRequest) error {
	var reply UpdateProductChargeV2Response
	if err := a.api.client.Call("Plugin.UpdateProductChargeV2", UpdateProductChargeV2Request{Context: context, ProductChargeId: productChargeId, Request: request, RequestJSON: jsonSidecar(request)}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type DeleteProductChargeV2Request struct {
	Context         RequestContext
	ProductChargeId uint
}
type DeleteProductChargeV2Response struct {
	Error error
}

func (m *apiRPCServer) DeleteProductChargeV2(req DeleteProductChargeV2Request, resp *DeleteProductChargeV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err := impl.V2().Products().DeleteProductCharge(req.Context, req.ProductChargeId)
	resp.Error = encodableError(err)
	return nil
}

func (a rpcProductsV2API) DeleteProductCharge(context RequestContext, productChargeId uint) error {
	var reply DeleteProductChargeV2Response
	if err := a.api.client.Call("Plugin.DeleteProductChargeV2", DeleteProductChargeV2Request{Context: context, ProductChargeId: productChargeId}, &reply); err != nil {
		return err
	}
	return reply.Error
}
