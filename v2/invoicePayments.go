package v2

import "time"

// InvoicePaymentRequest creates or updates a payment on an invoice. Fields
// follow the external API's invoice payment body.
type InvoicePaymentRequest struct {
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	Date             time.Time `json:"date"`
	Description      string    `json:"description"`
	AccountNo        string    `json:"accountNo"`
	OrderNumber      string    `json:"orderNumber"`
	PaymentReference string    `json:"paymentReference"`
	// IsHistorical: the payment was booked in the system a historical invoice
	// came from; it settles the invoice without ledger entries. Read on
	// create, kept on update.
	IsHistorical bool `json:"isHistorical"`
}

// InvoicePdfRequest selects how GetInvoicePdf renders, as the query of the
// external API's invoice PDF route.
type InvoicePdfRequest struct {
	// Language of the document; empty means the buyer's language, else the
	// organization's system language.
	Language string `json:"lang"`
}
