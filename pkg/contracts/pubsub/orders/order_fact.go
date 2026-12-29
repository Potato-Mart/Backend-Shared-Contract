package orders

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	analytics "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/sales"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping/shipping_enums"
)

// OrderFact is the immutable analytical projection of an order event.
//
// Append new fields at the end and keep them omitempty: Insights hashes the
// encoded fact in field order. DeliveryCategory, DeliverySubdivisionCode,
// PlacedAt, MerchandiseDiscountNet and GiftCardCount are absent when the
// producer predates them or does not know the value. Absent means unknown,
// never zero and never a default category or state. The fact names no guest
// buyer and carries no contact detail or code derived from one, because
// order-events has several subscribers.
type OrderFact struct {
	FactID               string                    `json:"fact_id"`
	OrderNumber          string                    `json:"order_number"`
	RetailCustomerNumber string                    `json:"retail_customer_number,omitempty"`
	OrganisationAccessID string                    `json:"organisation_access_id,omitempty"`
	Status               string                    `json:"status"`
	Channel              string                    `json:"channel,omitempty"`
	ItemCount            int                       `json:"item_count"`
	Total                money.Money               `json:"total"`
	Items                []analytics.OrderItemFact `json:"items,omitempty"`
	// MarketCode, DepotCode, and CountryCode are the denormalized geography
	// the event belongs to. Empty values provide no geographic evidence; a
	// consumer that persists a geographically scoped record must fail closed
	// rather than defaulting them.
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	DepotCode      string                `json:"depot_code,omitempty"`
	FactOccurredAt time.Time             `json:"fact_occurred_at"`
	// Revision is the order revision the fact was projected from, so a
	// consumer can reject a fact older than the one it holds.
	Revision int64 `json:"revision,omitempty"`
	// CampaignID is the marketing campaign the order is attributed to.
	CampaignID string `json:"campaign_id,omitempty"`
	// SubdivisionCode is the delivery address state or territory code (for
	// example VIC), empty for pickup or when no delivery address is known.
	SubdivisionCode string `json:"subdivision_code,omitempty"`
	// ShippingAmount is the delivery fee charged, as charged (GST included:
	// no delivery GST is computed). Omitted by producers that predate it.
	ShippingAmount *money.Money `json:"shipping_amount,omitempty"`
	// DeliveryCategory is who gets the order to the buyer when the fact was
	// made. It is also absent for an order with no category, such as a digital
	// gift card order.
	DeliveryCategory shipping_enums.DeliveryCategory `json:"delivery_category,omitempty"`
	// DeliverySubdivisionCode is the ISO 3166-2 state or territory of the
	// address the order is delivered to (for example AU-VIC). Unlike
	// SubdivisionCode it never falls back to the depot's state: it is absent for
	// an order that is not delivered and when the address states no state.
	DeliverySubdivisionCode geography.SubdivisionCode `json:"delivery_subdivision_code,omitempty"`
	// PlacedAt is when the buyer placed the order. FactOccurredAt is when the
	// order event, such as the payment, happened.
	PlacedAt *time.Time `json:"placed_at,omitempty"`
	// MerchandiseDiscountNet is what promotions, the merchandise coupon and
	// staff manual discounts took off the merchandise in total, before GST and
	// never negative. A special price (group, clearance or quick sale price) is
	// the price, not a discount, and delivery discounts, gift cards sold, and
	// points or gift cards used to pay are not in it. An explicit zero means no
	// discount. Merchandise before discounts is the sum of
	// NetAmount - OrderDiscountNet over Items that are not gift cards, plus this.
	MerchandiseDiscountNet *money.Money `json:"merchandise_discount_net,omitempty"`
	// GiftCardCount is how many gift cards the order sold: cards, not order
	// lines. An explicit zero means none.
	GiftCardCount *int64 `json:"gift_card_count,omitempty"`
}
