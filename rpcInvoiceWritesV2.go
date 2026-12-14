package shared

import (
	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// Invoice reads and writes of plugin API v2 that match the external API:
// one invoice, its PDF, deleting it, and its payments.
// Served only by hosts that expose v2 (v2.VersionedAPI); others answer
// v2.ErrUnsupported.

type GetInvoiceV2Request struct {
	Context   RequestContext
	InvoiceId uint
}
type GetInvoiceV2Response struct {
	Invoice v2.Invoice
	Error   error
}

func (m *apiRPCServer) GetInvoiceV2(req GetInvoiceV2Request, resp *GetInvoiceV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	invoice, err := impl.V2().Invoices().GetInvoice(req.Context, req.InvoiceId)
	resp.Invoice = invoice
	resp.Error = encodableError(err)
	return nil
}

func (a rpcInvoicesV2API) GetInvoice(context RequestContext, invoiceId uint) (v2.Invoice, error) {
	var reply GetInvoiceV2Response
	if err := a.api.client.Call("Plugin.GetInvoiceV2", GetInvoiceV2Request{Context: context, InvoiceId: invoiceId}, &reply); err != nil {
		return v2.Invoice{}, err
	}
	return reply.Invoice, reply.Error
}

type DeleteInvoiceV2Request struct {
	Context   RequestContext
	InvoiceId uint
}
type DeleteInvoiceV2Response struct {
	ErrorResponse v2.InvoiceErrorResponse
	Error         error
}

func (m *apiRPCServer) DeleteInvoiceV2(req DeleteInvoiceV2Request, resp *DeleteInvoiceV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	err, errorResponse := impl.V2().Invoices().DeleteInvoice(req.Context, req.InvoiceId)
	resp.ErrorResponse = errorResponse
	resp.Error = encodableError(err)
	return nil
}

func (a rpcInvoicesV2API) DeleteInvoice(context RequestContext, invoiceId uint) (error, v2.InvoiceErrorResponse) {
	var reply DeleteInvoiceV2Response
	if err := a.api.client.Call("Plugin.DeleteInvoiceV2", DeleteInvoiceV2Request{Context: context, InvoiceId: invoiceId}, &reply); err != nil {
		return err, v2.InvoiceErrorResponse{}
	}
	return reply.Error, reply.ErrorResponse
}

type GetInvoicePdfV2Request struct {
	Context   RequestContext
	InvoiceId uint
	Request   v2.InvoicePdfRequest
}
type GetInvoicePdfV2Response struct {
	Pdf   []byte
	Error error
}

func (m *apiRPCServer) GetInvoicePdfV2(req GetInvoicePdfV2Request, resp *GetInvoicePdfV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	pdf, err := impl.V2().Invoices().GetInvoicePdf(req.Context, req.InvoiceId, req.Request)
	resp.Pdf = pdf
	resp.Error = encodableError(err)
	return nil
}

func (a rpcInvoicesV2API) GetInvoicePdf(context RequestContext, invoiceId uint, request v2.InvoicePdfRequest) ([]byte, error) {
	var reply GetInvoicePdfV2Response
	if err := a.api.client.Call("Plugin.GetInvoicePdfV2", GetInvoicePdfV2Request{Context: context, InvoiceId: invoiceId, Request: request}, &reply); err != nil {
		return nil, err
	}
	return reply.Pdf, reply.Error
}

type CreateInvoicePaymentV2Request struct {
	Context   RequestContext
	InvoiceId uint
	Request   v2.InvoicePaymentRequest
}
type CreateInvoicePaymentV2Response struct {
	PaymentId uint
	Error     error
}

func (m *apiRPCServer) CreateInvoicePaymentV2(req CreateInvoicePaymentV2Request, resp *CreateInvoicePaymentV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	paymentId, err := impl.V2().Invoices().CreateInvoicePayment(req.Context, req.InvoiceId, req.Request)
	resp.PaymentId = paymentId
	resp.Error = encodableError(err)
	return nil
}

func (a rpcInvoicesV2API) CreateInvoicePayment(context RequestContext, invoiceId uint, request v2.InvoicePaymentRequest) (uint, error) {
	var reply CreateInvoicePaymentV2Response
	if err := a.api.client.Call("Plugin.CreateInvoicePaymentV2", CreateInvoicePaymentV2Request{Context: context, InvoiceId: invoiceId, Request: request}, &reply); err != nil {
		return 0, err
	}
	return reply.PaymentId, reply.Error
}

type UpdateInvoicePaymentV2Request struct {
	Context   RequestContext
	InvoiceId uint
	PaymentId uint
	Request   v2.InvoicePaymentRequest
}
type UpdateInvoicePaymentV2Response struct {
	Error error
}

func (m *apiRPCServer) UpdateInvoicePaymentV2(req UpdateInvoicePaymentV2Request, resp *UpdateInvoicePaymentV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	resp.Error = encodableError(impl.V2().Invoices().UpdateInvoicePayment(req.Context, req.InvoiceId, req.PaymentId, req.Request))
	return nil
}

func (a rpcInvoicesV2API) UpdateInvoicePayment(context RequestContext, invoiceId uint, paymentId uint, request v2.InvoicePaymentRequest) error {
	var reply UpdateInvoicePaymentV2Response
	if err := a.api.client.Call("Plugin.UpdateInvoicePaymentV2", UpdateInvoicePaymentV2Request{Context: context, InvoiceId: invoiceId, PaymentId: paymentId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type DeleteInvoicePaymentV2Request struct {
	Context   RequestContext
	InvoiceId uint
	PaymentId uint
}
type DeleteInvoicePaymentV2Response struct {
	Error error
}

func (m *apiRPCServer) DeleteInvoicePaymentV2(req DeleteInvoicePaymentV2Request, resp *DeleteInvoicePaymentV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	resp.Error = encodableError(impl.V2().Invoices().DeleteInvoicePayment(req.Context, req.InvoiceId, req.PaymentId))
	return nil
}

func (a rpcInvoicesV2API) DeleteInvoicePayment(context RequestContext, invoiceId uint, paymentId uint) error {
	var reply DeleteInvoicePaymentV2Response
	if err := a.api.client.Call("Plugin.DeleteInvoicePaymentV2", DeleteInvoicePaymentV2Request{Context: context, InvoiceId: invoiceId, PaymentId: paymentId}, &reply); err != nil {
		return err
	}
	return reply.Error
}
