package shared

import (
	"errors"
	"testing"
	"time"

	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// parityHost is a host exposing the v2 invoice, payment, journal entry and
// product media writes; it records what reached it.
type parityHost struct {
	API
	calls []string
	got   map[string]any
}

func (h *parityHost) record(call string, organizationId uint, value any) {
	h.calls = append(h.calls, call)
	if h.got == nil {
		h.got = map[string]any{}
	}
	h.got[call] = value
	h.got[call+".organization"] = organizationId
}

func (h *parityHost) V2() v2.API { return parityV2{host: h} }

type parityV2 struct {
	v2.API
	host *parityHost
}

func (s parityV2) Invoices() v2.InvoicesAPI             { return parityInvoices{host: s.host} }
func (s parityV2) JournalEntries() v2.JournalEntriesAPI { return parityJournal{host: s.host} }
func (s parityV2) Products() v2.ProductsAPI             { return parityProducts{host: s.host} }

type parityInvoices struct {
	v2.InvoicesAPI
	host *parityHost
}

func (s parityInvoices) GetInvoice(context RequestContext, invoiceId uint) (v2.Invoice, error) {
	s.host.record("GetInvoice", context.OrganizationId, invoiceId)
	return v2.Invoice{InvoiceId: int32(invoiceId), InvoicePrefix: "INV"}, nil
}

func (s parityInvoices) DeleteInvoice(context RequestContext, invoiceId uint) (error, v2.InvoiceErrorResponse) {
	s.host.record("DeleteInvoice", context.OrganizationId, invoiceId)
	if invoiceId == 13 {
		return errors.New("invoiceLocked"), v2.InvoiceErrorResponse{ErrorField: "date"}
	}
	return nil, v2.InvoiceErrorResponse{}
}

func (s parityInvoices) GetInvoicePdf(context RequestContext, invoiceId uint, request v2.InvoicePdfRequest) ([]byte, error) {
	s.host.record("GetInvoicePdf", context.OrganizationId, request.Language)
	return []byte("%PDF-1.7"), nil
}

func (s parityInvoices) CreateInvoicePayment(context RequestContext, invoiceId uint, request v2.InvoicePaymentRequest) (uint, error) {
	s.host.record("CreateInvoicePayment", context.OrganizationId, request)
	return 55, nil
}

func (s parityInvoices) UpdateInvoicePayment(context RequestContext, invoiceId uint, paymentId uint, request v2.InvoicePaymentRequest) error {
	s.host.record("UpdateInvoicePayment", context.OrganizationId, [2]uint{invoiceId, paymentId})
	return nil
}

func (s parityInvoices) DeleteInvoicePayment(context RequestContext, invoiceId uint, paymentId uint) error {
	s.host.record("DeleteInvoicePayment", context.OrganizationId, [2]uint{invoiceId, paymentId})
	return errors.New("paymentNotFound")
}

type parityJournal struct {
	v2.JournalEntriesAPI
	host *parityHost
}

func (s parityJournal) CreateJournalEntry(context RequestContext, request v2.JournalEntryRequest) (uint, error) {
	s.host.record("CreateJournalEntry", context.OrganizationId, request)
	return 900, nil
}

func (s parityJournal) UpdateJournalEntry(context RequestContext, journalEntryId uint, request v2.JournalEntryRequest) error {
	s.host.record("UpdateJournalEntry", context.OrganizationId, journalEntryId)
	return nil
}

func (s parityJournal) DeleteJournalEntry(context RequestContext, journalEntryId uint) error {
	s.host.record("DeleteJournalEntry", context.OrganizationId, journalEntryId)
	return nil
}

type parityProducts struct {
	v2.ProductsAPI
	host *parityHost
}

func (s parityProducts) AddProductMedia(context RequestContext, productId uint, request v2.ProductMediaUploadRequest) ([]v2.ProductMediaUploadResult, error) {
	s.host.record("AddProductMedia", context.OrganizationId, request.Items)
	return []v2.ProductMediaUploadResult{{MediaFileId: 3, Filename: request.Items[0].Filename, Success: true}, {Filename: "x.exe", Error: "unsupported content type"}}, nil
}

func (s parityProducts) DeleteProductMedia(context RequestContext, productId uint, request v2.ProductMediaDeleteRequest) error {
	s.host.record("DeleteProductMedia", context.OrganizationId, request.MediaFileIds)
	return nil
}

func (s parityProducts) ReorderProductMedia(context RequestContext, productId uint, request v2.ProductMediaReorderRequest) error {
	s.host.record("ReorderProductMedia", context.OrganizationId, request.Items)
	return nil
}

func TestInvoiceWritesV2OverRPC(t *testing.T) {
	host := &parityHost{}
	invoices := featureReadClient(t, host).V2().Invoices()
	context := RequestContext{OrganizationId: 7}

	invoice, err := invoices.GetInvoice(context, 41)
	if err != nil || invoice.InvoiceId != 41 || invoice.InvoicePrefix != "INV" || host.got["GetInvoice.organization"] != uint(7) {
		t.Fatalf("invoice %+v %v", invoice, err)
	}
	if err, refused := invoices.DeleteInvoice(context, 13); err == nil || err.Error() != "invoiceLocked" || refused.ErrorField != "date" {
		t.Fatalf("refused delete %v %+v", err, refused)
	}
	if err, _ := invoices.DeleteInvoice(context, 41); err != nil {
		t.Fatal(err)
	}
	pdf, err := invoices.GetInvoicePdf(context, 41, v2.InvoicePdfRequest{Language: "en"})
	if err != nil || string(pdf) != "%PDF-1.7" || host.got["GetInvoicePdf"] != "en" {
		t.Fatalf("pdf %q %v", pdf, err)
	}

	payment := v2.InvoicePaymentRequest{Amount: 12.5, Currency: "EUR", Date: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), PaymentReference: "REF-1", IsHistorical: true}
	paymentId, err := invoices.CreateInvoicePayment(context, 41, payment)
	if err != nil || paymentId != 55 {
		t.Fatalf("payment %d %v", paymentId, err)
	}
	if got := host.got["CreateInvoicePayment"].(v2.InvoicePaymentRequest); got.Amount != 12.5 || !got.Date.Equal(payment.Date) || !got.IsHistorical || got.PaymentReference != "REF-1" {
		t.Fatalf("payment reached host as %+v", got)
	}
	if err := invoices.UpdateInvoicePayment(context, 41, 55, payment); err != nil || host.got["UpdateInvoicePayment"] != [2]uint{41, 55} {
		t.Fatalf("update %v %v", err, host.got["UpdateInvoicePayment"])
	}
	if err := invoices.DeleteInvoicePayment(context, 41, 55); err == nil || err.Error() != "paymentNotFound" {
		t.Fatalf("delete error lost: %v", err)
	}
}

func TestJournalEntryWritesV2OverRPC(t *testing.T) {
	host := &parityHost{}
	journal := featureReadClient(t, host).V2().JournalEntries()
	context := RequestContext{OrganizationId: 7}

	entry := v2.JournalEntryRequest{JournalId: 2, Currency: "EUR", JournalLines: []v2.JournalLineRequest{{AccountNo: "2410", Debit: 10}, {AccountNo: "5000", Credit: 10}}}
	id, err := journal.CreateJournalEntry(context, entry)
	if err != nil || id != 900 {
		t.Fatalf("create %d %v", id, err)
	}
	if got := host.got["CreateJournalEntry"].(v2.JournalEntryRequest); len(got.JournalLines) != 2 || got.JournalLines[1].Credit != 10 || host.got["CreateJournalEntry.organization"] != uint(7) {
		t.Fatalf("entry reached host as %+v", got)
	}
	if err := journal.UpdateJournalEntry(context, 900, entry); err != nil || host.got["UpdateJournalEntry"] != uint(900) {
		t.Fatalf("update %v", err)
	}
	if err := journal.DeleteJournalEntry(context, 900); err != nil || host.got["DeleteJournalEntry"] != uint(900) {
		t.Fatalf("delete %v", err)
	}
}

func TestProductMediaV2OverRPC(t *testing.T) {
	host := &parityHost{}
	products := featureReadClient(t, host).V2().Products()
	context := RequestContext{OrganizationId: 7}

	results, err := products.AddProductMedia(context, 12, v2.ProductMediaUploadRequest{Items: []v2.ProductMediaUpload{{Filename: "front.jpg", Content: []byte{0xff, 0xd8, 0xff}, ContentType: "image/jpeg"}}})
	if err != nil || len(results) != 2 || !results[0].Success || results[0].MediaFileId != 3 || results[1].Error == "" {
		t.Fatalf("results %+v %v", results, err)
	}
	if got := host.got["AddProductMedia"].([]v2.ProductMediaUpload); len(got) != 1 || len(got[0].Content) != 3 || got[0].Content[0] != 0xff {
		t.Fatalf("upload reached host as %+v", got)
	}
	if err := products.DeleteProductMedia(context, 12, v2.ProductMediaDeleteRequest{MediaFileIds: []uint{3, 4}}); err != nil || len(host.got["DeleteProductMedia"].([]uint)) != 2 {
		t.Fatalf("delete %v", err)
	}
	if err := products.ReorderProductMedia(context, 12, v2.ProductMediaReorderRequest{Items: []v2.ProductMediaOrder{{MediaFileId: 4, SortOrder: 1}}}); err != nil || host.got["ReorderProductMedia"].([]v2.ProductMediaOrder)[0].MediaFileId != 4 {
		t.Fatalf("reorder %v", err)
	}
}

func TestParityWritesV2OnHostWithoutV2(t *testing.T) {
	v2api := featureReadClient(t, &v1Host{}).V2()
	context := RequestContext{OrganizationId: 7}
	unsupported := func(name string, err error) {
		t.Helper()
		if err == nil || err.Error() != v2.ErrUnsupported.Error() {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := v2api.Invoices().GetInvoice(context, 1)
	unsupported("GetInvoice", err)
	err, _ = v2api.Invoices().DeleteInvoice(context, 1)
	unsupported("DeleteInvoice", err)
	_, err = v2api.Invoices().GetInvoicePdf(context, 1, v2.InvoicePdfRequest{})
	unsupported("GetInvoicePdf", err)
	_, err = v2api.Invoices().CreateInvoicePayment(context, 1, v2.InvoicePaymentRequest{})
	unsupported("CreateInvoicePayment", err)
	unsupported("UpdateInvoicePayment", v2api.Invoices().UpdateInvoicePayment(context, 1, 2, v2.InvoicePaymentRequest{}))
	unsupported("DeleteInvoicePayment", v2api.Invoices().DeleteInvoicePayment(context, 1, 2))
	_, err = v2api.JournalEntries().CreateJournalEntry(context, v2.JournalEntryRequest{})
	unsupported("CreateJournalEntry", err)
	unsupported("UpdateJournalEntry", v2api.JournalEntries().UpdateJournalEntry(context, 1, v2.JournalEntryRequest{}))
	unsupported("DeleteJournalEntry", v2api.JournalEntries().DeleteJournalEntry(context, 1))
	_, err = v2api.Products().AddProductMedia(context, 1, v2.ProductMediaUploadRequest{})
	unsupported("AddProductMedia", err)
	unsupported("DeleteProductMedia", v2api.Products().DeleteProductMedia(context, 1, v2.ProductMediaDeleteRequest{}))
	unsupported("ReorderProductMedia", v2api.Products().ReorderProductMedia(context, 1, v2.ProductMediaReorderRequest{}))
}
