package payments

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	analytics "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/sales"
)

// RefundFact is the immutable analytical projection of a refund event.
type RefundFact struct {
	FactID      string                     `json:"fact_id"`
	RefundID    string                     `json:"refund_id"`
	OrderNumber string                     `json:"order_number"`
	Status      string                     `json:"status"`
	Amount      money.Money                `json:"amount"`
	Items       []analytics.RefundItemFact `json:"items,omitempty"`
	// MarketCode and CountryCode are the denormalized geography the event
	// belongs to. Empty values provide no geographic evidence; a consumer
	// that persists a geographically scoped record must fail closed rather
	// than defaulting them.
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	FactOccurredAt time.Time             `json:"fact_occurred_at"`
	// RequestID is the refund request the refund executed, when it came from
	// one, and Method the refund method.
	RequestID string `json:"request_id,omitempty"`
	Method    string `json:"method,omitempty"`
	// ReasonCode is the refund's reason code (the refunds reason vocabulary;
	// empty means other or unknown).
	ReasonCode string `json:"reason_code,omitempty"`
	// MerchandiseNet and MerchandiseTax split the merchandise part of Amount
	// into its value before GST and the GST in it; ShippingAmount is the
	// delivery part, as charged (GST included). TaxEvidence says how the GST
	// was found: RefundTaxEvidenceLineApportioned (from the refunded lines'
	// frozen tax) or RefundTaxEvidenceUnapportioned (an amount-only refund
	// with no line, so the split is not known and MerchandiseNet is absent).
	MerchandiseNet *money.Money `json:"merchandise_net,omitempty"`
	MerchandiseTax *money.Money `json:"merchandise_tax,omitempty"`
	ShippingAmount *money.Money `json:"shipping_amount,omitempty"`
	TaxEvidence    string       `json:"tax_evidence,omitempty"`
	// GiftCardSale marks the refund of a gift card sale: a liability reversal,
	// never a merchandise revenue refund.
	GiftCardSale bool `json:"gift_card_sale,omitempty"`
	// Channel and BuyerType copy the refunded order's sales channel and buyer
	// type (retail, wholesale or guest), so revenue can be netted per
	// dimension without an order lookup.
	Channel   string `json:"channel,omitempty"`
	BuyerType string `json:"buyer_type,omitempty"`
}

// Refund tax evidence values for RefundFact.TaxEvidence.
const (
	RefundTaxEvidenceLineApportioned = "line_apportioned"
	RefundTaxEvidenceUnapportioned   = "unapportioned"
)
