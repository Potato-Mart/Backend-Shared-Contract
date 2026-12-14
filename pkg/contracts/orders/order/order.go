package order

import (
	"time"

	geography "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/commerce/commerce_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/temporal"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/buyer"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/fulfilment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/group_order"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order/order_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping/shipping_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment/payment_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/promotion"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/quote"
)

// Buyer describes who is buying, independently of Channel. POS is a
// channel, not a buyer type — see sales.BuyerContext. Optional pointer
// so it is omitted entirely when unset.
type Order struct {
	ID          string `json:"id"`
	OrderNumber string `json:"order_number"`
	// MarketCode is the immutable commercial market the order was placed
	// in. It is captured when the cart is created and never re-derived
	// from country or currency.
	MarketCode string `json:"market_code"`
	// CountryCode is the denormalized country of MarketCode, carried so a
	// country-scoped staff query is a plain indexed match.
	CountryCode       geography.CountryCode         `json:"country_code,omitempty"`
	Channel           commerce_enums.OrderType      `json:"channel"`
	Status            order_enums.SalesOrderStatus  `json:"status"`
	DeferredPayment   *DeferredPaymentAuthorization `json:"deferred_payment,omitempty"`
	PaymentStatus     payment_enums.PaymentStatus   `json:"payment_status"`
	PaymentMethod     payment_enums.PaymentMethod   `json:"payment_method"`
	FulfillmentStatus order_enums.FulfillmentStatus `json:"fulfillment_status"`
	// FulfillmentGeneration identifies the current requested product composition
	// for physical work. Orders advances it when a product amendment requires
	// a new stock check. A packing shortage reduction can preserve the active
	// generation and advance the packing revision. Evidence from older
	// generations cannot authorize shipment. Zero identifies legacy or unknown evidence.
	FulfillmentGeneration int64          `json:"fulfillment_generation,omitempty"`
	Customer              party.PartyRef `json:"customer"`

	Buyer                *buyer.BuyerContext                   `json:"buyer,omitempty"`
	FulfilmentLocation   shipping.FulfilmentLocationSnapshot   `json:"fulfilment_location"`
	GroupOrder           *group_order.GroupOrderContext        `json:"group_order,omitempty"`
	GroupOrderFulfilment *group_order.GroupOrderFulfilmentPlan `json:"group_order_fulfilment,omitempty"`
	Items                []OrderItem                           `json:"items"`
	SourceDevice         SourceDevice                          `json:"source_device,omitempty"`

	// ── Shipping & billing ────────────────────────────────────────────
	Billing *party.ContactAddress `json:"billing,omitempty"`
	// DeliveryAddress is the current order destination used for future
	// fulfilment documents. FulfilmentLocation.DeliveryAddress remains the
	// immutable checkout and eligibility snapshot; when this override is absent,
	// consumers may fall back to that snapshot for legacy orders.
	DeliveryAddress  *party.ContactAddress           `json:"delivery_address,omitempty"`
	ShippingMethod   shipping_enums.ShippingRateName `json:"shipping_method,omitempty"`
	ShippingZoneID   string                          `json:"shipping_zone_id,omitempty"`
	ShippingRateID   string                          `json:"shipping_rate_id,omitempty"`
	ShippingPackages []packaging.PhysicalPackage     `json:"shipping_packages,omitempty"`

	// ── Delivery scheduling ───────────────────────────────────────────
	// ExpectedDeliveryDate/Time are the promised delivery slot, set by
	// staff or checkout — distinct from the DeliveredAt lifecycle
	// timestamp recorded after the fact.
	ExpectedDeliveryDate temporal.Date                 `json:"expected_delivery_date,omitempty"`
	ExpectedDeliveryTime temporal.TimeOfDay            `json:"expected_delivery_time,omitempty"`
	DeliveryMethod       shipping_enums.DeliveryMethod `json:"delivery_method,omitempty"`
	// OutsourcedCarrier names the third-party delivery company; set only
	// when DeliveryMethod is outsourced.
	OutsourcedCarrier string `json:"outsourced_carrier,omitempty"`
	// DeliverySelection preserves the accepted company and window for Supply.
	DeliverySelection *shipping.DeliverySelection `json:"delivery_selection,omitempty"`
	// ProductionDate is the depot intake (production) date, computed by
	// Orders at order time from its preparation rules. Supply uses it when
	// booking the carrier. It is absent when Orders has not computed one.
	ProductionDate *temporal.Date `json:"production_date,omitempty"`

	// ── Money ─────────────────────────────────────────────────────────
	// Subtotal is merchandise before promotion discounts. Total is the commercial
	// order obligation: merchandise after discounts, plus ShippingAmount less
	// ShippingDiscountAmount, plus applicable tax, tip and surcharge.
	// Points and gift cards are tenders; they never reduce Total or
	// become promotion discounts. TaxAmount may already be included in inclusive prices.
	// Orders created before v53.85.0 have a zero ShippingDiscountAmount and
	// may carry a delivery coupon as an order-level tender instead.
	Subtotal       money.Money `json:"subtotal"`
	DiscountAmount money.Money `json:"discount_amount"`
	// ManualDiscount is Pricing's evidence of a cart-level manual discount,
	// frozen from the accepted quote. It applies to merchandise after
	// promotions and the coupon, never to shipping; Pricing has already
	// allocated it onto the item price snapshots and tax. Omitted when the
	// order had no manual discount.
	ManualDiscount *quote.CartManualDiscountEvidence `json:"manual_discount,omitempty"`
	// DiscountAdjustments are the staff discount adjustments edits added to
	// the order after it was created, in applied order, frozen from Pricing.
	// They sit beside ManualDiscount, which an edit never replaces, and are
	// already included in DiscountAmount and the item price snapshots.
	// Omitted when the order has none.
	DiscountAdjustments []quote.OrderDiscountAdjustment `json:"discount_adjustments,omitempty"`
	// ShippingAmount is the gross delivery fee, before any coupon waiver.
	ShippingAmount money.Money `json:"shipping_amount"`
	// ShippingDiscountAmount is the part of ShippingAmount waived by a
	// delivery coupon; it reduces Total and is not a payment or tender. No
	// GST is charged on the waived part. Zero when no fee was waived.
	ShippingDiscountAmount money.Money `json:"shipping_discount_amount"`
	// ShippingDiscountCouponCode is the coupon that waived the delivery fee.
	// Omitted when ShippingDiscountAmount is zero.
	ShippingDiscountCouponCode string      `json:"shipping_discount_coupon_code,omitempty"`
	TaxAmount                  money.Money `json:"tax_amount"`
	// TipAmount and SurchargeAmount surface card-terminal-applied
	// extras. They are part of the customer-paid total and must appear
	// on tax invoices.
	// Cashout is intentionally not on Order - it is a parallel cash
	// withdrawal that does not change the order's payable total - and
	// lives only on Payment / TerminalTransaction.
	TipAmount       money.Money `json:"tip_amount,omitempty"`
	SurchargeAmount money.Money `json:"surcharge_amount,omitempty"`
	Total           money.Money `json:"total"`

	CouponCode string `json:"coupon_code,omitempty"`
	// CouponNames are the coupon's localized names frozen from Pricing when
	// the order was placed, so a later rename or deletion does not change the
	// receipt. Omitted when the order has no coupon, the coupon had no names,
	// or the order predates v53.82.0; readers then fall back to benefit text.
	CouponNames           []localization.LocalizedName     `json:"coupon_names,omitempty"`
	PromotionApplications []promotion.PromotionApplication `json:"promotion_applications"`
	PromotionSavings      []promotion.PromotionSaving      `json:"promotion_savings,omitempty"`
	PointRedemption       *PointRedemptionSnapshot         `json:"point_redemption,omitempty"`
	RewardRedemptions     []RewardRedemptionSnapshot       `json:"reward_redemptions,omitempty"`
	GiftCardRedemptions   []GiftCardRedemptionSnapshot     `json:"gift_card_redemptions,omitempty"`
	// GiftCardIssues are the gift cards this order sold (till sales only),
	// one per sold card. Each names the OrderItem that carries its face
	// value; such an item is face value, outside the tax scope, moves no
	// stock and earns no points. Omitted when the order sold no gift card.
	GiftCardIssues []OrderGiftCardIssue `json:"gift_card_issues,omitempty"`
	// TenderPlan is the split-tender plan of a POS sale paid with several
	// external tenders: its parts settle Total less GiftCardRedemptions and
	// PointRedemption. PaymentMethod stays the primary external tender.
	// Omitted when the sale was not split.
	TenderPlan           *TenderPlanSnapshot              `json:"tender_plan,omitempty"`
	TrackingNumber       string                           `json:"tracking_number,omitempty"`
	TrackingURL          string                           `json:"tracking_url,omitempty"`
	Packing              *fulfilment.OrderPackingProgress `json:"packing,omitempty"`
	PackingRevision      int64                            `json:"packing_revision,omitempty"`
	FulfillmentReadiness order_enums.FulfillmentReadiness `json:"fulfillment_readiness"`
	CustomerNote         string                           `json:"customer_note,omitempty"`
	InternalNote         string                           `json:"internal_note,omitempty"`
	Tags                 []string                         `json:"tags,omitempty"`

	// AdAttribution is the read-only paid-advertising origin of the order,
	// derived at checkout from the client's ad click and never written by a
	// client afterwards. It is absent for an order that did not come from an
	// ad, which is not the same as an unknown origin, and it carries no
	// personal data.
	AdAttribution *AdAttribution `json:"ad_attribution,omitempty"`

	// PlacedByStaff is set by Orders when a staff member placed the order on
	// the buyer's behalf through a delegated wholesale session, and is absent
	// for an order the buyer placed. It is staff evidence: customer read
	// models reduce it to a boolean.
	PlacedByStaff *PlacedByStaff `json:"placed_by_staff,omitempty"`

	// ── Lifecycle timestamps ──────────────────────────────────────────
	ConfirmedAt      *time.Time `json:"confirmed_at,omitempty"`
	PaidAt           *time.Time `json:"paid_at,omitempty"`
	CancelledAt      *time.Time `json:"cancelled_at,omitempty"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
	ShippedAt        *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt      *time.Time `json:"delivered_at,omitempty"`
	PickingStartedAt *time.Time `json:"picking_started_at,omitempty"`
	PackedAt         *time.Time `json:"packed_at,omitempty"`

	History []security.HistoryEntry `json:"history,omitempty"`

	audit.AuditFields
}
