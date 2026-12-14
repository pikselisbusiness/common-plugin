package v2

import "time"

// ProductVariation is one product's place in its variation group.
type ProductVariation struct {
	ProductId         uint   `json:"productId"`
	Articule          string `json:"articule"`
	IsMainProduct     bool   `json:"isMainProduct"`
	AttributeValueIds []uint `json:"attributeValueIds"`
	// GalleryMode decides the photos the shop shows for this variation:
	// inherit, replace, prepend or append.
	GalleryMode            string `json:"galleryMode"`
	UseSeparateName        bool   `json:"useSeparateName"`
	UseSeparateDescription bool   `json:"useSeparateDescription"`
	UseSeparateSlug        bool   `json:"useSeparateSlug"`
}

type ProductVariationsResponse struct {
	Variations []ProductVariation `json:"variations"`
	TotalCount int64              `json:"totalCount"`
}

// ProductVariationsGenerateRequest starts a variation group on the product,
// which becomes its main product with these attribute values (one per axis).
type ProductVariationsGenerateRequest struct {
	AttributeValueIds []uint `json:"attributeValueIds"`
}

type ProductVariationAssignItem struct {
	ProductId         uint   `json:"productId"`
	AttributeValueIds []uint `json:"attributeValueIds"`
}

// ProductVariationsAssignRequest adds existing products to the product's group.
// A product that already belongs to a group is left as it is.
type ProductVariationsAssignRequest struct {
	Products []ProductVariationAssignItem `json:"products"`
}

// ProductVariationUpdateRequest changes the product's variation. Fields left
// nil keep their value; AttributeValueIds, when given, replaces the values.
type ProductVariationUpdateRequest struct {
	AttributeValueIds      []uint  `json:"attributeValueIds"`
	IsMainProduct          *bool   `json:"isMainProduct"`
	GalleryMode            *string `json:"galleryMode"`
	UseSeparateName        *bool   `json:"useSeparateName"`
	UseSeparateDescription *bool   `json:"useSeparateDescription"`
	UseSeparateSlug        *bool   `json:"useSeparateSlug"`
}

// ProductFeatureValueAssignRequest names one feature value of the product.
// The product is the call's productId.
type ProductFeatureValueAssignRequest struct {
	FeatureId uint `json:"featureId"`
	ValueId   uint `json:"valueId"`
}

// ProductFeatureValuesRemoveRequest removes every value of one feature from
// the product.
type ProductFeatureValuesRemoveRequest struct {
	FeatureId uint `json:"featureId"`
}

// ProductPriceRule is a price or discount rule. EntityType is product,
// category, priceGroup, brand or all; TargetType all, company, companyGroup
// or priceField; RuleType salePrice, saleDiscount, purchasePrice or
// purchaseDiscount.
type ProductPriceRule struct {
	PriceRuleID     uint     `json:"priceRuleId"`
	EntityType      string   `json:"entityType"`
	EntityID        *uint    `json:"entityId,omitempty"`
	TargetType      string   `json:"targetType"`
	TargetID        *int32   `json:"targetId,omitempty"`
	PriceField      *string  `json:"priceField,omitempty"`
	QuantityFrom    int      `json:"quantityFrom"`
	QuantityTo      int      `json:"quantityTo"`
	RuleType        string   `json:"ruleType"`
	Price           *float64 `json:"price,omitempty"`
	DiscountPercent *float64 `json:"discountPercent,omitempty"`
	DiscountAmount  *float64 `json:"discountAmount,omitempty"`
	Currency        string   `json:"currency"`
	ValidFrom       *string  `json:"validFrom,omitempty"`
	ValidTo         *string  `json:"validTo,omitempty"`
	Priority        int      `json:"priority"`
	Name            string   `json:"name,omitempty"`
	Description     string   `json:"description,omitempty"`
	IsActive        bool     `json:"isActive"`
	CreatedAt       string   `json:"createdAt,omitempty"`
	UpdatedAt       string   `json:"updatedAt,omitempty"`
}

// ProductPriceRulesRequest is the query of GetProductPriceRules.
type ProductPriceRulesRequest struct {
	// RuleType filters the rules; empty returns all.
	RuleType string `json:"ruleType"`
}

type ProductPriceRulesResponse struct {
	PriceRules []ProductPriceRule `json:"priceRules"`
	TotalCount int64              `json:"totalCount"`
}

// ProductPriceRulesReplaceRequest is the body of ReplaceProductPriceRules: the
// product's rules become these.
type ProductPriceRulesReplaceRequest struct {
	Rules []ProductPriceRuleInput `json:"rules"`
}

// ProductPriceRuleInput is one rule to store.
type ProductPriceRuleInput struct {
	EntityType      string   `json:"entityType"`
	EntityID        *uint    `json:"entityId"`
	TargetType      string   `json:"targetType"`
	TargetID        *int32   `json:"targetId"`
	RuleType        string   `json:"ruleType"`
	QuantityFrom    int      `json:"quantityFrom"`
	QuantityTo      int      `json:"quantityTo"`
	Price           *float64 `json:"price"`
	PriceWithVat    *float64 `json:"priceWithVat"`
	DiscountPercent *float64 `json:"discountPercent"`
	DiscountAmount  *float64 `json:"discountAmount"`
	Currency        string   `json:"currency"`
	ValidFrom       *string  `json:"validFrom"`
	ValidTo         *string  `json:"validTo"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
}

// ProductPriceTiersRequest is the query of GetProductPriceTiers.
type ProductPriceTiersRequest struct {
	CompanyId            *int32  `json:"companyId"`
	Currency             string  `json:"currency"`
	BasePrice            float64 `json:"basePrice"`
	IncludeDiscountTiers bool    `json:"includeDiscountTiers"`
}

type ProductPriceTiersResponse struct {
	ProductID uint                   `json:"productId"`
	Currency  string                 `json:"currency"`
	Tiers     []ProductPriceTierInfo `json:"tiers"`
}

type ProductPriceTierInfo struct {
	QuantityFrom    int     `json:"quantityFrom"`
	QuantityTo      int     `json:"quantityTo"`
	QuantityLabel   string  `json:"quantityLabel"`
	UnitPrice       float64 `json:"unitPrice"`
	DiscountPercent float64 `json:"discountPercent"`
	SavePerUnit     float64 `json:"savePerUnit"`
}

// ProductCharge is a charge added to a product's price (a deposit, an
// eco-fee). CalculationType is percentage, fixedAmount or perUnit; TargetType
// all, company or companyGroup.
type ProductCharge struct {
	ID              uint               `json:"id"`
	ProductID       uint               `json:"productId"`
	ChargeTypeID    uint               `json:"chargeTypeId"`
	ChargeType      *ProductChargeType `json:"chargeType,omitempty"`
	CalculationType string             `json:"calculationType"`
	Percentage      *float64           `json:"percentage,omitempty"`
	Amount          *float64           `json:"amount,omitempty"`
	Currency        string             `json:"currency"`
	IsTaxable       *bool              `json:"isTaxable,omitempty"`
	TaxPercentage   *float64           `json:"taxPercentage,omitempty"`
	ValidFrom       time.Time          `json:"validFrom"`
	ValidTo         time.Time          `json:"validTo"`
	IsActive        bool               `json:"isActive"`
	TargetType      string             `json:"targetType"`
	TargetID        *int32             `json:"targetId,omitempty"`
}

// ProductChargeType is the kind of charge a ProductCharge applies.
type ProductChargeType struct {
	ID              uint    `json:"id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	CalculationType string  `json:"calculationType"`
	DefaultPercent  float64 `json:"defaultPercent,omitempty"`
	DefaultAmount   float64 `json:"defaultAmount,omitempty"`
	DefaultCurrency string  `json:"defaultCurrency,omitempty"`
	IsTaxable       bool    `json:"isTaxable"`
	TaxPercentage   float64 `json:"taxPercentage,omitempty"`
	DebitAccountNo  string  `json:"debitAccountNo"`
	CreditAccountNo string  `json:"creditAccountNo"`
	IsActive        bool    `json:"isActive"`
}

// ProductChargeCreateRequest is the body of CreateProductCharge. The product
// is the call's productId. CalculationType empty inherits the charge type's.
type ProductChargeCreateRequest struct {
	ChargeTypeID    uint      `json:"chargeTypeId"`
	CalculationType string    `json:"calculationType"`
	Percentage      *float64  `json:"percentage"`
	Amount          *float64  `json:"amount"`
	Currency        string    `json:"currency"`
	IsTaxable       *bool     `json:"isTaxable"`
	TaxPercentage   *float64  `json:"taxPercentage"`
	ValidFrom       time.Time `json:"validFrom"`
	ValidTo         time.Time `json:"validTo"`
	IsActive        *bool     `json:"isActive"`
	// TargetType defaults to all.
	TargetType string `json:"targetType"`
	TargetID   *int32 `json:"targetId"`
}

// ProductChargeUpdateRequest is the body of UpdateProductCharge; nil fields
// keep their value.
type ProductChargeUpdateRequest struct {
	ChargeTypeID    *uint      `json:"chargeTypeId"`
	CalculationType *string    `json:"calculationType"`
	Percentage      *float64   `json:"percentage"`
	Amount          *float64   `json:"amount"`
	Currency        *string    `json:"currency"`
	IsTaxable       *bool      `json:"isTaxable"`
	TaxPercentage   *float64   `json:"taxPercentage"`
	ValidFrom       *time.Time `json:"validFrom"`
	ValidTo         *time.Time `json:"validTo"`
	IsActive        *bool      `json:"isActive"`
	TargetType      *string    `json:"targetType"`
	TargetID        *int32     `json:"targetId"`
}

// ProductChargesRequest is the query of GetProductChargesBulk.
type ProductChargesRequest struct {
	ProductIds []uint `json:"productIds"`
	// CompanyId keeps only the charges that apply to this company.
	CompanyId *int32 `json:"companyId"`
}

type ProductChargesBulkItem struct {
	ProductID      uint            `json:"productId"`
	ProductCharges []ProductCharge `json:"productCharges"`
}
