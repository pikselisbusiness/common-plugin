package v2

import (
	"reflect"
	"sort"
	"testing"
)

// signatureExceptions predate the rule; the list only shrinks.
var signatureExceptions = map[string]bool{
	"CommerceChannels.GetCommerceChannelByUUID": true,
	"Companies.GetCompaniesByID":                true,
	"Extensions.SetEntityExtensionData":         true,
	"Invoices.InvoiceExistsByDocument":          true,
	"Invoices.PatchInvoice":                     true,
	"Issues.SetIssueCustomFieldValue":           true,
	"Products.GetProductsByID":                  true,
	"ReferenceData.GetCountryByName":            true,
	"Repairs.AddRepairImages":                   true,
	"Sequences.NextId":                          true,
	"Stocks.GetAvailableProductQuantity":        true,
	"Stocks.GetProductStocksWarehouses":         true,
}

// TestHostCallSignatures holds the v2 call shape: the request context, then
// the ids a REST path would carry, then at most one request struct for what a
// body or query would carry. A host call cannot gain a parameter later
// without breaking hosts and plugin test fakes; a struct can gain a field.
func TestHostCallSignatures(t *testing.T) {
	contextType := reflect.TypeOf(RequestContext{})
	api := reflect.TypeOf((*API)(nil)).Elem()
	var violations []string
	for i := 0; i < api.NumMethod(); i++ {
		group := api.Method(i)
		groupType := group.Type.Out(0)
		if groupType.Kind() != reflect.Interface {
			continue
		}
		for j := 0; j < groupType.NumMethod(); j++ {
			method := groupType.Method(j)
			name := group.Name + "." + method.Name
			if !validHostCall(method.Type, contextType) && !signatureExceptions[name] {
				violations = append(violations, name+" "+method.Type.String())
			}
		}
	}
	sort.Strings(violations)
	for _, violation := range violations {
		t.Errorf("v2 call takes context, path ids, then one request struct: %s", violation)
	}
}

func validHostCall(method reflect.Type, contextType reflect.Type) bool {
	if method.NumIn() == 0 || method.In(0) != contextType {
		return false
	}
	seenRequest := false
	for k := 1; k < method.NumIn(); k++ {
		param := method.In(k)
		switch {
		case seenRequest:
			return false
		case param.Kind() == reflect.Uint:
		case param.Kind() == reflect.Struct:
			seenRequest = true
		default:
			return false
		}
	}
	return true
}
