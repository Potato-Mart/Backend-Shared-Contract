package sales

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// OrderItemFact is the immutable product and merchandising snapshot used by
// sales rollups. Dimension values are canonical identifiers captured at purchase
// time, so later catalogue edits cannot rewrite historical analytics.
type OrderItemFact struct {
	ProductFactDimensions
	// ProductName is captured for order rollups only; refund facts remain
	// bound to the shared ProductFactDimensions.
	ProductName string      `json:"product_name,omitempty"`
	Gross       money.Money `json:"gross"`
	// PromotionAllocations records frozen proportions of this paid line.
	// Historical facts omit it when the producer lacks allocation evidence.
	PromotionAllocations []OrderItemPromotionAllocation `json:"promotion_allocations,omitempty"`
	// NetAmount is the line's merchandise value before GST, after every
	// discount already inside the line (promotions, the special discount and
	// staff adjustments), and TaxAmount the GST on it: Gross = NetAmount +
	// TaxAmount. OrderDiscountNet is the line's share, before GST, of an
	// order-level discount collected outside the line amounts (the
	// merchandise coupon), so net revenue = NetAmount − OrderDiscountNet.
	// Each is omitted by producers that predate them.
	NetAmount        *money.Money `json:"net_amount,omitempty"`
	TaxAmount        *money.Money `json:"tax_amount,omitempty"`
	OrderDiscountNet *money.Money `json:"order_discount_net,omitempty"`
	// GiftCard marks a gift card sold on the order: a liability, never
	// merchandise revenue.
	GiftCard bool `json:"gift_card,omitempty"`
}
