package shared

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
	"testing"

	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// sidecarHost records what the older v2 writes delivered and answers reads
// with zero-value pointers set.
type sidecarHost struct {
	API
	got map[string]any
}

func (h *sidecarHost) V2() v2.API { return sidecarV2{host: h} }

type sidecarV2 struct {
	v2.API
	host *sidecarHost
}

func (s sidecarV2) Companies() v2.CompaniesAPI         { return sidecarCompanies{host: s.host} }
func (s sidecarV2) Orders() v2.OrdersAPI               { return sidecarOrders{host: s.host} }
func (s sidecarV2) OrderPayments() v2.OrderPaymentsAPI { return sidecarPayments{host: s.host} }
func (s sidecarV2) Repairs() v2.RepairsAPI             { return sidecarRepairs{host: s.host} }

type sidecarCompanies struct {
	v2.CompaniesAPI
	host *sidecarHost
}

func (s sidecarCompanies) PatchCompany(context RequestContext, companyId uint, request v2.CompanyPatchRequest) (v2.CompanyMutateResponse, error) {
	s.host.got["PatchCompany"] = request
	return v2.CompanyMutateResponse{CompanyId: companyId}, nil
}

type sidecarOrders struct {
	v2.OrdersAPI
	host *sidecarHost
}

func (s sidecarOrders) PatchOrder(context RequestContext, orderId uint, request v2.OrderPatchRequest) (v2.OrderMutateResponse, error) {
	s.host.got["PatchOrder"] = request
	return v2.OrderMutateResponse{OrderID: orderId}, nil
}

func (s sidecarOrders) GetOrder(context RequestContext, orderId uint) (v2.OrderDetail, error) {
	zero := 0.0
	sameDay := 0
	return v2.OrderDetail{LineItems: []v2.OrderLine{{TaxAmount: &zero}}, Shipments: []v2.OrderShipment{{ID: 8, TrackingNumber: "TRK-1", EstimatedDeliveryDays: &sameDay, Lines: []v2.OrderShipmentLine{{OrderLineId: 1, Quantity: 2}}}}}, nil
}

type sidecarPayments struct {
	v2.OrderPaymentsAPI
	host *sidecarHost
}

func (s sidecarPayments) UpdateOrderPayment(context RequestContext, paymentId uint, request v2.OrderPaymentUpdateRequest) (v2.OrderPaymentMutateResponse, error) {
	s.host.got["UpdateOrderPayment"] = request
	return v2.OrderPaymentMutateResponse{}, nil
}

func (s sidecarPayments) GetOrderPayments(context RequestContext, request v2.OrderPaymentsRequest) (v2.OrderPaymentsResponse, error) {
	empty := ""
	return v2.OrderPaymentsResponse{Payments: []v2.OrderPayment{{PaymentID: 1, ProviderTransactionID: &empty}}, TotalCount: 1}, nil
}

type sidecarRepairs struct {
	v2.RepairsAPI
	host *sidecarHost
}

func (s sidecarRepairs) PatchRepair(context RequestContext, repairId uint, request v2.RepairPatchRequest) (v2.RepairMutateResponse, error) {
	s.host.got["PatchRepair"] = request
	return v2.RepairMutateResponse{RepairId: repairId}, nil
}

func TestOlderV2CallsKeepZeroPointers(t *testing.T) {
	host := &sidecarHost{got: map[string]any{}}
	api := featureReadClient(t, host).V2()
	context := RequestContext{OrganizationId: 7}
	off, zero, empty := false, 0.0, ""

	if _, err := api.Companies().PatchCompany(context, 3, v2.CompanyPatchRequest{IsVerified: &off, Website: &empty}); err != nil {
		t.Fatal(err)
	}
	if got := host.got["PatchCompany"].(v2.CompanyPatchRequest); got.IsVerified == nil || *got.IsVerified || got.Website == nil || *got.Website != "" || got.Name != nil {
		t.Fatalf("company patch reached host as %+v", got)
	}

	if _, err := api.Orders().PatchOrder(context, 4, v2.OrderPatchRequest{PaymentIsCod: &off, TrackingNumber: &empty}); err != nil {
		t.Fatal(err)
	}
	if got := host.got["PatchOrder"].(v2.OrderPatchRequest); got.PaymentIsCod == nil || *got.PaymentIsCod || got.TrackingNumber == nil || got.PaymentMethod != nil {
		t.Fatalf("order patch reached host as %+v", got)
	}

	if _, err := api.OrderPayments().UpdateOrderPayment(context, 5, v2.OrderPaymentUpdateRequest{Amount: &zero}); err != nil {
		t.Fatal(err)
	}
	if got := host.got["UpdateOrderPayment"].(v2.OrderPaymentUpdateRequest); got.Amount == nil || *got.Amount != 0 {
		t.Fatalf("payment update reached host as %+v", got)
	}

	if _, err := api.Repairs().PatchRepair(context, 6, v2.RepairPatchRequest{IsWarrantable: &off}); err != nil {
		t.Fatal(err)
	}
	if got := host.got["PatchRepair"].(v2.RepairPatchRequest); got.IsWarrantable == nil || *got.IsWarrantable {
		t.Fatalf("repair patch reached host as %+v", got)
	}

	order, err := api.Orders().GetOrder(context, 4)
	if err != nil || len(order.LineItems) != 1 || order.LineItems[0].TaxAmount == nil {
		t.Fatalf("order line tax amount 0 lost: %+v %v", order.LineItems, err)
	}
	if len(order.Shipments) != 1 || order.Shipments[0].TrackingNumber != "TRK-1" || order.Shipments[0].EstimatedDeliveryDays == nil || len(order.Shipments[0].Lines) != 1 {
		t.Fatalf("order shipments %+v", order.Shipments)
	}
	payments, err := api.OrderPayments().GetOrderPayments(context, v2.OrderPaymentsRequest{})
	if err != nil || len(payments.Payments) != 1 || payments.Payments[0].ProviderTransactionID == nil {
		t.Fatalf("payment transaction id lost: %+v %v", payments, err)
	}
}

// A request from a plugin on an older SDK carries no JSON copy: the host uses
// the gob value as before.
func TestSidecarFallsBackToGob(t *testing.T) {
	gobValue := v2.CompanyPatchRequest{Website: new(string)}
	if got := fromJSONSidecar(nil, gobValue); got.Website != gobValue.Website {
		t.Fatal("empty sidecar must keep the gob value")
	}
	if got := fromJSONSidecar([]byte("not json"), gobValue); got.Website != gobValue.Website {
		t.Fatal("broken sidecar must keep the gob value")
	}
}

// pointerTypesWithoutJSON lose nothing that matters over gob:
// ProductCreateEdit's only pointer is MediaReorder, where an empty list means
// no reordering, and a JSON copy would send its media bytes twice.
var pointerTypesWithoutJSON = map[string]bool{
	"ProductCreateEditRequest": true,
	"ProductPatchRequest":      true,
}

// TestRPCPointerTypesCarryJSON requires every RPC request and response field
// whose v2 type holds a pointer, directly or in a nested v2 type, to travel
// with a JSON copy: a sibling []byte field named after it with a JSON suffix.
func TestRPCPointerTypesCarryJSON(t *testing.T) {
	v2Types := parseStructs(t, "v2")
	needsJSON := map[string]bool{}
	var visit func(name string, seen map[string]bool) bool
	visit = func(name string, seen map[string]bool) bool {
		st, ok := v2Types[name]
		if !ok || seen[name] {
			return false
		}
		seen[name] = true
		for _, field := range st.Fields.List {
			if _, ok := field.Type.(*ast.StarExpr); ok {
				return true
			}
			if nested := innerIdent(field.Type); nested != "" && visit(nested, seen) {
				return true
			}
		}
		return false
	}
	for name := range v2Types {
		if visit(name, map[string]bool{}) {
			needsJSON[name] = true
		}
	}

	var missing []string
	used := map[string]bool{}
	for wrapper, st := range parseStructs(t, ".") {
		fields := map[string]bool{}
		for _, field := range st.Fields.List {
			for _, name := range field.Names {
				fields[name.Name] = true
			}
		}
		for _, field := range st.Fields.List {
			v2Name := innerV2Selector(field.Type)
			if v2Name == "" || !needsJSON[v2Name] || len(field.Names) == 0 {
				continue
			}
			if pointerTypesWithoutJSON[v2Name] {
				used[v2Name] = true
				continue
			}
			if !fields[field.Names[0].Name+"JSON"] {
				missing = append(missing, wrapper+"."+field.Names[0].Name+" (v2."+v2Name+")")
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("gob drops zero-value pointers in these fields; add a JSON copy (rpcJSONSidecar.go): %v", missing)
	}
	for name := range pointerTypesWithoutJSON {
		if !used[name] {
			t.Errorf("remove %s from pointerTypesWithoutJSON", name)
		}
	}
}

func parseStructs(t *testing.T, dir string) map[string]*ast.StructType {
	t.Helper()
	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	structs := map[string]*ast.StructType{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				if ts, ok := node.(*ast.TypeSpec); ok {
					if st, ok := ts.Type.(*ast.StructType); ok {
						structs[ts.Name.Name] = st
					}
				}
				return true
			})
		}
	}
	return structs
}

// innerIdent is the named type inside slices and maps of a v2 field.
func innerIdent(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.ArrayType:
		return innerIdent(e.Elt)
	case *ast.MapType:
		return innerIdent(e.Value)
	}
	return ""
}

// innerV2Selector is X of a wrapper field typed v2.X, []v2.X or map[...]v2.X.
func innerV2Selector(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		if pkg, ok := e.X.(*ast.Ident); ok && pkg.Name == "v2" {
			return e.Sel.Name
		}
	case *ast.ArrayType:
		return innerV2Selector(e.Elt)
	case *ast.MapType:
		return innerV2Selector(e.Value)
	}
	return ""
}
