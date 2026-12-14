package v2

import "time"

// OrderDocumentRequest is the query of GetOrderPdf and GetOrderHtml.
type OrderDocumentRequest struct {
	// Language of the document; empty uses the organization's.
	Language string `json:"lang"`
}

// OrderStatusChangeRequest is the body of ChangeOrderStatus.
type OrderStatusChangeRequest struct {
	StatusId uint `json:"statusId"`
}

// OrderStatusCreateRequest is the body of CreateOrderStatus.
type OrderStatusCreateRequest struct {
	OrderStatus OrderStatusCreate `json:"orderStatus"`
}

// OrderStatusCreate is a new order status. Code is required and unique in the
// organization, so a plugin finds its status again by it in every environment
// (ids differ). Without a status letter a free one is chosen.
type OrderStatusCreate struct {
	Code         string `json:"code"`
	StatusLetter string `json:"statusLetter,omitempty"`
	// Name is required.
	Name string `json:"name"`
	// Translations of the name by language code (lt, en, ru).
	Translations        map[string]OrderStatusTranslation `json:"translations,omitempty"`
	Color               string                            `json:"color,omitempty"`
	IsOrderCompleted    bool                              `json:"isOrderCompleted"`
	IsCancelled         bool                              `json:"isCancelled"`
	IsWaitingForPayment bool                              `json:"isWaitingForPayment"`
	ShowAsPaid          bool                              `json:"showAsPaid"`
	// IsActive defaults to true.
	IsActive *bool `json:"isActive,omitempty"`
	// IncludeInOrderedQuantity defaults to true.
	IncludeInOrderedQuantity *bool `json:"includeInOrderedQuantity,omitempty"`
}

// OrderStatusTranslation is one language's text of a status.
type OrderStatusTranslation struct {
	Name string `json:"name"`
}

// OrderStatusDetail is an order status with what a plugin needs to find and
// show it. Orders link to a status by its letter; name is in the
// organization's language.
type OrderStatusDetail struct {
	OrderStatus
	StatusLetter         string `json:"statusLetter"`
	Color                string `json:"color"`
	SortOrder            int32  `json:"sortOrder"`
	InvoicePrefix        string `json:"invoicePrefix"`
	SendEmail            bool   `json:"sendEmail"`
	ShowInEcommerce      bool   `json:"showInEcommerce"`
	CommentRequired      bool   `json:"commentRequired"`
	AttachPdfOnChange    bool   `json:"attachPdfOnChange"`
	DoNotPromptEmailText bool   `json:"doNotPromptEmailText"`
}

// OrderShipmentPatchRequest is the body of PatchOrderShipment. Only fields that
// are set change; addresses and line allocations change through UpdateOrder.
type OrderShipmentPatchRequest struct {
	Status                *string    `json:"status,omitempty"`
	TrackingNumber        *string    `json:"trackingNumber,omitempty"`
	ShippedAt             *time.Time `json:"shippedAt,omitempty"`
	DeliveredAt           *time.Time `json:"deliveredAt,omitempty"`
	CarrierID             *uint      `json:"carrierId,omitempty"`
	CarrierServiceID      *uint      `json:"carrierServiceId,omitempty"`
	DeliveryMethodID      *uint      `json:"deliveryMethodId,omitempty"`
	ShippingCarrierCode   *string    `json:"shippingCarrierCode,omitempty"`
	ShippingCarrierName   *string    `json:"shippingCarrierName,omitempty"`
	ShippingServiceCode   *string    `json:"shippingServiceCode,omitempty"`
	EstimatedDeliveryDate *time.Time `json:"estimatedDeliveryDate,omitempty"`
	ShippingAmount        *float64   `json:"shippingAmount,omitempty"`
	ShippingCurrency      *string    `json:"shippingCurrency,omitempty"`
}

// OrderShipment is one shipment of an order, as the external API shows it.
type OrderShipment struct {
	ID                      uint                 `json:"id,omitempty"`
	OrderId                 int32                `json:"orderId,omitempty"`
	SourceSystem            string               `json:"sourceSystem,omitempty"`
	ExternalID              string               `json:"externalId,omitempty"`
	ExternalShipmentGroupID int32                `json:"externalShipmentGroupId,omitempty"`
	ToAddress               OrderShipmentAddress `json:"toAddress"`
	FromAddress             OrderShipmentAddress `json:"fromAddress"`
	DeliveryContactId       int                  `json:"deliveryContactId,omitempty"`
	DeliveryContactName     string               `json:"deliveryContactName,omitempty"`
	DeliveryContactPhone    string               `json:"deliveryContactPhone,omitempty"`
	DeliveryContactEmail    string               `json:"deliveryContactEmail,omitempty"`
	DeliveryNotes           string               `json:"deliveryNotes,omitempty"`
	ShippingOptionId        string               `json:"shippingOptionId,omitempty"`
	ShippingCarrierCode     string               `json:"shippingCarrierCode,omitempty"`
	ShippingCarrierName     string               `json:"shippingCarrierName,omitempty"`
	ShippingServiceCode     string               `json:"shippingServiceCode,omitempty"`
	ShippingServiceType     string               `json:"shippingServiceType,omitempty"`
	ShippingPackageType     string               `json:"shippingPackageType,omitempty"`
	CarrierID               *uint                `json:"carrierId,omitempty"`
	CarrierServiceID        *uint                `json:"carrierServiceId,omitempty"`
	DeliveryMethodID        *uint                `json:"deliveryMethodId,omitempty"`
	Status                  string               `json:"status,omitempty"`
	TrackingNumber          string               `json:"trackingNumber,omitempty"`
	ShippingAmount          float64              `json:"shippingAmount,omitempty"`
	ShippingCurrency        string               `json:"shippingCurrency,omitempty"`
	EstimatedDeliveryDays   *int                 `json:"estimatedDeliveryDays,omitempty"`
	EstimatedDeliveryDate   *time.Time           `json:"estimatedDeliveryDate,omitempty"`
	ShipByDate              *time.Time           `json:"shipByDate,omitempty"`
	ShippedAt               *time.Time           `json:"shippedAt,omitempty"`
	DeliveredAt             *time.Time           `json:"deliveredAt,omitempty"`
	SortOrder               int32                `json:"sortOrder,omitempty"`
	Lines                   []OrderShipmentLine  `json:"lines,omitempty"`
}

// OrderShipmentAddress is the from or to address of a shipment.
type OrderShipmentAddress struct {
	AddressId   int    `json:"addressId,omitempty"`
	Source      string `json:"source,omitempty"`
	Alias       string `json:"alias,omitempty"`
	WarehouseId int32  `json:"warehouseId,omitempty"`
	CompanyId   int32  `json:"companyId,omitempty"`
	CompanyName string `json:"companyName,omitempty"`
	ContactName string `json:"contactName,omitempty"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	// Classification of the to-side: residential, commercial or empty.
	Classification string `json:"classification,omitempty"`
	AddressLine1   string `json:"addressLine1,omitempty"`
	AddressLine2   string `json:"addressLine2,omitempty"`
	AddressLine3   string `json:"addressLine3,omitempty"`
	City           string `json:"city,omitempty"`
	Region         string `json:"region,omitempty"`
	PostCode       string `json:"postCode,omitempty"`
	CountryCode    string `json:"countryCode,omitempty"`
	Phone          string `json:"phone,omitempty"`
}

// OrderShipmentLine is the quantity of one order line in a shipment.
type OrderShipmentLine struct {
	ID          uint    `json:"id,omitempty"`
	ShipmentId  uint    `json:"shipmentId,omitempty"`
	OrderLineId int32   `json:"orderLineId,omitempty"`
	LineIndex   *int    `json:"lineIndex,omitempty"`
	Quantity    float64 `json:"quantity"`
}
