package shared

import (
	"errors"
	"testing"
	"time"

	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

func (s parityV2) Orders() v2.OrdersAPI { return parityOrders{host: s.host} }

type parityOrders struct {
	v2.OrdersAPI
	host *parityHost
}

func (s parityOrders) DeleteOrder(context RequestContext, orderId uint) error {
	s.host.record("DeleteOrder", context.OrganizationId, orderId)
	if orderId == 13 {
		return errors.New("orderHasInvoice")
	}
	return nil
}

func (s parityOrders) GetOrderPdf(context RequestContext, orderId uint, request v2.OrderDocumentRequest) ([]byte, error) {
	s.host.record("GetOrderPdf", context.OrganizationId, request.Language)
	return []byte("%PDF-1.7"), nil
}

func (s parityOrders) GetOrderHtml(context RequestContext, orderId uint, request v2.OrderDocumentRequest) (string, error) {
	s.host.record("GetOrderHtml", context.OrganizationId, request.Language)
	return "<h1>Order</h1>", nil
}

func (s parityOrders) ChangeOrderStatus(context RequestContext, orderId uint, request v2.OrderStatusChangeRequest) (v2.OrderStatusDetail, error) {
	s.host.record("ChangeOrderStatus", context.OrganizationId, [2]uint{orderId, request.StatusId})
	return v2.OrderStatusDetail{OrderStatus: v2.OrderStatus{StatusId: request.StatusId, Code: "shipped"}, StatusLetter: "s"}, nil
}

func (s parityOrders) CreateOrderStatus(context RequestContext, request v2.OrderStatusCreateRequest) (v2.OrderStatusDetail, error) {
	s.host.record("CreateOrderStatus", context.OrganizationId, request.OrderStatus)
	return v2.OrderStatusDetail{OrderStatus: v2.OrderStatus{StatusId: 31, Code: request.OrderStatus.Code}}, nil
}

func (s parityOrders) PatchOrderShipment(context RequestContext, orderId uint, shipmentId uint, request v2.OrderShipmentPatchRequest) error {
	if shipmentId == 13 {
		return errors.New("shipmentNotFound")
	}
	s.host.record("PatchOrderShipment", context.OrganizationId, request)
	return nil
}

func (s parityProducts) DeleteProduct(context RequestContext, productId uint) error {
	s.host.record("DeleteProduct", context.OrganizationId, productId)
	return nil
}

func (s parityProducts) GetProductVariations(context RequestContext, productId uint) (v2.ProductVariationsResponse, error) {
	s.host.record("GetProductVariations", context.OrganizationId, productId)
	return v2.ProductVariationsResponse{Variations: []v2.ProductVariation{{ProductId: productId, IsMainProduct: true, AttributeValueIds: []uint{4, 9}}}, TotalCount: 1}, nil
}

func (s parityProducts) UpdateProductVariation(context RequestContext, productId uint, request v2.ProductVariationUpdateRequest) error {
	s.host.record("UpdateProductVariation", context.OrganizationId, request)
	return nil
}

func (s parityProducts) GenerateProductVariations(context RequestContext, productId uint, request v2.ProductVariationsGenerateRequest) error {
	s.host.record("GenerateProductVariations", context.OrganizationId, request.AttributeValueIds)
	return nil
}

func (s parityProducts) AssignProductVariations(context RequestContext, productId uint, request v2.ProductVariationsAssignRequest) error {
	s.host.record("AssignProductVariations", context.OrganizationId, request.Products)
	return errors.New("productInAnotherGroup")
}

func (s parityProducts) AssignProductFeatureValue(context RequestContext, productId uint, request v2.ProductFeatureValueAssignRequest) (uint, error) {
	s.host.record("AssignProductFeatureValue", context.OrganizationId, [3]uint{productId, request.FeatureId, request.ValueId})
	return 77, nil
}

func (s parityProducts) RemoveProductFeatureValue(context RequestContext, productId uint, request v2.ProductFeatureValueAssignRequest) error {
	s.host.record("RemoveProductFeatureValue", context.OrganizationId, [3]uint{productId, request.FeatureId, request.ValueId})
	return nil
}

func (s parityProducts) RemoveProductFeatureValues(context RequestContext, productId uint, request v2.ProductFeatureValuesRemoveRequest) (int64, error) {
	s.host.record("RemoveProductFeatureValues", context.OrganizationId, request.FeatureId)
	return 3, nil
}

func (s parityProducts) GetProductPriceRules(context RequestContext, productId uint, request v2.ProductPriceRulesRequest) (v2.ProductPriceRulesResponse, error) {
	s.host.record("GetProductPriceRules", context.OrganizationId, request.RuleType)
	price := 9.5
	return v2.ProductPriceRulesResponse{PriceRules: []v2.ProductPriceRule{{PriceRuleID: 5, RuleType: request.RuleType, Price: &price}}, TotalCount: 1}, nil
}

func (s parityProducts) ReplaceProductPriceRules(context RequestContext, productId uint, request v2.ProductPriceRulesReplaceRequest) ([]uint, error) {
	s.host.record("ReplaceProductPriceRules", context.OrganizationId, request.Rules)
	return []uint{5, 6}, nil
}

func (s parityProducts) GetProductPriceTiers(context RequestContext, productId uint, request v2.ProductPriceTiersRequest) (v2.ProductPriceTiersResponse, error) {
	s.host.record("GetProductPriceTiers", context.OrganizationId, request)
	return v2.ProductPriceTiersResponse{ProductID: productId, Currency: request.Currency, Tiers: []v2.ProductPriceTierInfo{{QuantityFrom: 10, UnitPrice: 8}}}, nil
}

func (s parityProducts) GetProductCharges(context RequestContext, productId uint) ([]v2.ProductCharge, error) {
	s.host.record("GetProductCharges", context.OrganizationId, productId)
	notTaxable := false
	return []v2.ProductCharge{{ID: 2, ProductID: productId, IsTaxable: &notTaxable, ChargeType: &v2.ProductChargeType{Code: "deposit"}}}, nil
}

func (s parityProducts) GetProductChargesBulk(context RequestContext, request v2.ProductChargesRequest) ([]v2.ProductChargesBulkItem, error) {
	s.host.record("GetProductChargesBulk", context.OrganizationId, request.ProductIds)
	return []v2.ProductChargesBulkItem{{ProductID: request.ProductIds[0]}}, nil
}

func (s parityProducts) CreateProductCharge(context RequestContext, productId uint, request v2.ProductChargeCreateRequest) (uint, error) {
	s.host.record("CreateProductCharge", context.OrganizationId, request)
	return 21, nil
}

func (s parityProducts) UpdateProductCharge(context RequestContext, productChargeId uint, request v2.ProductChargeUpdateRequest) error {
	if request.IsActive == nil {
		return errors.New("isActive lost")
	}
	s.host.record("UpdateProductCharge", context.OrganizationId, request)
	return nil
}

func (s parityProducts) DeleteProductCharge(context RequestContext, productChargeId uint) error {
	s.host.record("DeleteProductCharge", context.OrganizationId, productChargeId)
	return errors.New("productChargeNotFound")
}

func TestOrderWritesV2OverRPC(t *testing.T) {
	host := &parityHost{}
	orders := featureReadClient(t, host).V2().Orders()
	context := RequestContext{OrganizationId: 7}

	if err := orders.DeleteOrder(context, 13); err == nil || err.Error() != "orderHasInvoice" {
		t.Fatalf("refused delete %v", err)
	}
	if err := orders.DeleteOrder(context, 41); err != nil || host.got["DeleteOrder.organization"] != uint(7) {
		t.Fatal(err)
	}
	pdf, err := orders.GetOrderPdf(context, 41, v2.OrderDocumentRequest{Language: "en"})
	if err != nil || string(pdf) != "%PDF-1.7" || host.got["GetOrderPdf"] != "en" {
		t.Fatalf("pdf %q %v", pdf, err)
	}
	html, err := orders.GetOrderHtml(context, 41, v2.OrderDocumentRequest{Language: "lt"})
	if err != nil || html != "<h1>Order</h1>" || host.got["GetOrderHtml"] != "lt" {
		t.Fatalf("html %q %v", html, err)
	}
	status, err := orders.ChangeOrderStatus(context, 41, v2.OrderStatusChangeRequest{StatusId: 5})
	if err != nil || status.StatusId != 5 || status.StatusLetter != "s" || host.got["ChangeOrderStatus"] != [2]uint{41, 5} {
		t.Fatalf("status %+v %v", status, err)
	}
	active := false
	created, err := orders.CreateOrderStatus(context, v2.OrderStatusCreateRequest{OrderStatus: v2.OrderStatusCreate{Code: "ordered_from_supplier", Name: "Ordered", IsActive: &active, Translations: map[string]v2.OrderStatusTranslation{"lt": {Name: "Užsakyta"}}}})
	if err != nil || created.StatusId != 31 || created.Code != "ordered_from_supplier" {
		t.Fatalf("created %+v %v", created, err)
	}
	if got := host.got["CreateOrderStatus"].(v2.OrderStatusCreate); got.IsActive == nil || *got.IsActive || got.Translations["lt"].Name != "Užsakyta" || got.IncludeInOrderedQuantity != nil {
		t.Fatalf("status reached host as %+v", got)
	}
	tracking := "TRK-1"
	shippedAt := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)
	noCharge := 0.0
	if err := orders.PatchOrderShipment(context, 41, 8, v2.OrderShipmentPatchRequest{TrackingNumber: &tracking, ShippedAt: &shippedAt, ShippingAmount: &noCharge}); err != nil {
		t.Fatal(err)
	}
	if err := orders.PatchOrderShipment(context, 41, 13, v2.OrderShipmentPatchRequest{}); err == nil || err.Error() != "shipmentNotFound" {
		t.Fatalf("shipment error lost: %v", err)
	}
	if got := host.got["PatchOrderShipment"].(v2.OrderShipmentPatchRequest); got.Status != nil || got.DeliveredAt != nil || got.ShippingAmount == nil || *got.ShippingAmount != 0 {
		t.Fatalf("unset fields reached host as set: %+v", got)
	}
}

func TestProductWritesV2OverRPC(t *testing.T) {
	host := &parityHost{}
	products := featureReadClient(t, host).V2().Products()
	context := RequestContext{OrganizationId: 7}

	if err := products.DeleteProduct(context, 12); err != nil || host.got["DeleteProduct"] != uint(12) {
		t.Fatalf("delete %v", err)
	}

	variations, err := products.GetProductVariations(context, 12)
	if err != nil || variations.TotalCount != 1 || !variations.Variations[0].IsMainProduct || len(variations.Variations[0].AttributeValueIds) != 2 {
		t.Fatalf("variations %+v %v", variations, err)
	}
	mode := "replace"
	if err := products.UpdateProductVariation(context, 12, v2.ProductVariationUpdateRequest{GalleryMode: &mode}); err != nil {
		t.Fatal(err)
	}
	if got := host.got["UpdateProductVariation"].(v2.ProductVariationUpdateRequest); got.GalleryMode == nil || *got.GalleryMode != "replace" || got.IsMainProduct != nil {
		t.Fatalf("variation update reached host as %+v", got)
	}
	if err := products.GenerateProductVariations(context, 12, v2.ProductVariationsGenerateRequest{AttributeValueIds: []uint{4}}); err != nil || len(host.got["GenerateProductVariations"].([]uint)) != 1 {
		t.Fatalf("generate %v", err)
	}
	if err := products.AssignProductVariations(context, 12, v2.ProductVariationsAssignRequest{Products: []v2.ProductVariationAssignItem{{ProductId: 13}}}); err == nil || err.Error() != "productInAnotherGroup" {
		t.Fatalf("assign error lost: %v", err)
	}

	assignmentId, err := products.AssignProductFeatureValue(context, 12, v2.ProductFeatureValueAssignRequest{FeatureId: 2, ValueId: 3})
	if err != nil || assignmentId != 77 || host.got["AssignProductFeatureValue"] != [3]uint{12, 2, 3} {
		t.Fatalf("assign feature %d %v", assignmentId, err)
	}
	if err := products.RemoveProductFeatureValue(context, 12, v2.ProductFeatureValueAssignRequest{FeatureId: 2, ValueId: 3}); err != nil || host.got["RemoveProductFeatureValue"] != [3]uint{12, 2, 3} {
		t.Fatalf("remove feature %v", err)
	}
	if removed, err := products.RemoveProductFeatureValues(context, 12, v2.ProductFeatureValuesRemoveRequest{FeatureId: 2}); err != nil || removed != 3 {
		t.Fatalf("remove features %d %v", removed, err)
	}

	rules, err := products.GetProductPriceRules(context, 12, v2.ProductPriceRulesRequest{RuleType: "salePrice"})
	if err != nil || rules.TotalCount != 1 || rules.PriceRules[0].Price == nil || *rules.PriceRules[0].Price != 9.5 {
		t.Fatalf("rules %+v %v", rules, err)
	}
	ids, err := products.ReplaceProductPriceRules(context, 12, v2.ProductPriceRulesReplaceRequest{Rules: []v2.ProductPriceRuleInput{{EntityType: "product", RuleType: "salePrice", QuantityFrom: 1, QuantityTo: 9}, {EntityType: "product", RuleType: "salePrice", QuantityFrom: 10}}})
	if err != nil || len(ids) != 2 || len(host.got["ReplaceProductPriceRules"].([]v2.ProductPriceRuleInput)) != 2 {
		t.Fatalf("replace rules %v %v", ids, err)
	}
	companyId := int32(40)
	tiers, err := products.GetProductPriceTiers(context, 12, v2.ProductPriceTiersRequest{CompanyId: &companyId, Currency: "EUR", IncludeDiscountTiers: true})
	if err != nil || tiers.Currency != "EUR" || len(tiers.Tiers) != 1 {
		t.Fatalf("tiers %+v %v", tiers, err)
	}
	if got := host.got["GetProductPriceTiers"].(v2.ProductPriceTiersRequest); got.CompanyId == nil || *got.CompanyId != 40 || !got.IncludeDiscountTiers {
		t.Fatalf("tiers query reached host as %+v", got)
	}

	charges, err := products.GetProductCharges(context, 12)
	if err != nil || len(charges) != 1 || charges[0].ChargeType == nil || charges[0].ChargeType.Code != "deposit" || charges[0].IsTaxable == nil || *charges[0].IsTaxable {
		t.Fatalf("charges %+v %v", charges, err)
	}
	bulk, err := products.GetProductChargesBulk(context, v2.ProductChargesRequest{ProductIds: []uint{12, 13}})
	if err != nil || len(bulk) != 1 || bulk[0].ProductID != 12 {
		t.Fatalf("bulk charges %+v %v", bulk, err)
	}
	amount := 0.1
	validFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	chargeId, err := products.CreateProductCharge(context, 12, v2.ProductChargeCreateRequest{ChargeTypeID: 3, Amount: &amount, Currency: "EUR", ValidFrom: validFrom})
	if err != nil || chargeId != 21 {
		t.Fatalf("create charge %d %v", chargeId, err)
	}
	if got := host.got["CreateProductCharge"].(v2.ProductChargeCreateRequest); got.Amount == nil || *got.Amount != 0.1 || !got.ValidFrom.Equal(validFrom) || got.Percentage != nil {
		t.Fatalf("charge reached host as %+v", got)
	}
	off := false
	if err := products.UpdateProductCharge(context, 21, v2.ProductChargeUpdateRequest{IsActive: &off}); err != nil || host.got["UpdateProductCharge"] == nil || *host.got["UpdateProductCharge"].(v2.ProductChargeUpdateRequest).IsActive {
		t.Fatalf("update charge %v", err)
	}
	if err := products.DeleteProductCharge(context, 21); err == nil || err.Error() != "productChargeNotFound" {
		t.Fatalf("delete charge error lost: %v", err)
	}
}

func TestOrderProductWritesV2OnHostWithoutV2(t *testing.T) {
	v2api := featureReadClient(t, &v1Host{}).V2()
	context := RequestContext{OrganizationId: 7}
	unsupported := func(name string, err error) {
		t.Helper()
		if err == nil || err.Error() != v2.ErrUnsupported.Error() {
			t.Errorf("%s: %v", name, err)
		}
	}
	orders, products := v2api.Orders(), v2api.Products()
	var err error

	unsupported("DeleteOrder", orders.DeleteOrder(context, 1))
	_, err = orders.GetOrderPdf(context, 1, v2.OrderDocumentRequest{})
	unsupported("GetOrderPdf", err)
	_, err = orders.GetOrderHtml(context, 1, v2.OrderDocumentRequest{})
	unsupported("GetOrderHtml", err)
	_, err = orders.ChangeOrderStatus(context, 1, v2.OrderStatusChangeRequest{})
	unsupported("ChangeOrderStatus", err)
	_, err = orders.CreateOrderStatus(context, v2.OrderStatusCreateRequest{})
	unsupported("CreateOrderStatus", err)
	unsupported("PatchOrderShipment", orders.PatchOrderShipment(context, 1, 2, v2.OrderShipmentPatchRequest{}))

	unsupported("DeleteProduct", products.DeleteProduct(context, 1))
	_, err = products.GetProductVariations(context, 1)
	unsupported("GetProductVariations", err)
	unsupported("UpdateProductVariation", products.UpdateProductVariation(context, 1, v2.ProductVariationUpdateRequest{}))
	unsupported("GenerateProductVariations", products.GenerateProductVariations(context, 1, v2.ProductVariationsGenerateRequest{}))
	unsupported("AssignProductVariations", products.AssignProductVariations(context, 1, v2.ProductVariationsAssignRequest{}))
	_, err = products.AssignProductFeatureValue(context, 1, v2.ProductFeatureValueAssignRequest{})
	unsupported("AssignProductFeatureValue", err)
	unsupported("RemoveProductFeatureValue", products.RemoveProductFeatureValue(context, 1, v2.ProductFeatureValueAssignRequest{}))
	_, err = products.RemoveProductFeatureValues(context, 1, v2.ProductFeatureValuesRemoveRequest{})
	unsupported("RemoveProductFeatureValues", err)
	_, err = products.GetProductPriceRules(context, 1, v2.ProductPriceRulesRequest{})
	unsupported("GetProductPriceRules", err)
	_, err = products.ReplaceProductPriceRules(context, 1, v2.ProductPriceRulesReplaceRequest{})
	unsupported("ReplaceProductPriceRules", err)
	_, err = products.GetProductPriceTiers(context, 1, v2.ProductPriceTiersRequest{})
	unsupported("GetProductPriceTiers", err)
	_, err = products.GetProductCharges(context, 1)
	unsupported("GetProductCharges", err)
	_, err = products.GetProductChargesBulk(context, v2.ProductChargesRequest{})
	unsupported("GetProductChargesBulk", err)
	_, err = products.CreateProductCharge(context, 1, v2.ProductChargeCreateRequest{})
	unsupported("CreateProductCharge", err)
	unsupported("UpdateProductCharge", products.UpdateProductCharge(context, 1, v2.ProductChargeUpdateRequest{}))
	unsupported("DeleteProductCharge", products.DeleteProductCharge(context, 1))
}
