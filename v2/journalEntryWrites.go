package v2

import "time"

// JournalEntryRequest creates or updates a manual journal entry. Fields
// follow the external API's journal entry body.
type JournalEntryRequest struct {
	CompanyId    uint                 `json:"companyId"`
	JournalId    uint                 `json:"journalId"`
	Date         time.Time            `json:"date"`
	Description  string               `json:"description"`
	Type         string               `json:"type"`
	Currency     string               `json:"currency"`
	ExternalRef  string               `json:"externalRef"`
	JournalLines []JournalLineRequest `json:"journalLines"`
}

// JournalLineRequest is one line of a JournalEntryRequest; on update a line
// with its JournalLineId replaces that line.
type JournalLineRequest struct {
	JournalLineId   uint    `json:"journalLineId"`
	AccountNo       string  `json:"accountNo"`
	Description     string  `json:"description"`
	Label           string  `json:"label"`
	Debit           float64 `json:"debit"`
	DebitReference  string  `json:"debitReference"`
	Credit          float64 `json:"credit"`
	CreditReference string  `json:"creditReference"`
	Currency        string  `json:"currency"`
}
