package pricebook

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// SellingPromotionTierTerms is one tier of a tiered-price deal, as shown to a
// customer. These are display facts, never executable rules: they carry no
// rule ids or priorities, and the publishing service alone decides whether a
// tier applies.
//
// Exactly one of UnitPrice, TotalPrice and DiscountBasisPoints states the
// offer the tier was authored with. Tiers of one deal may use different kinds,
// and a higher threshold may be a shallower discount than a lower one, so
// clients compare tiers by PromotionTotalPrice per unit rather than by the
// authored offer.
type SellingPromotionTierTerms struct {
	// MinimumBaseUnits is the tier's threshold: how many base units the cart
	// needs before this tier applies.
	MinimumBaseUnits int64 `json:"minimum_base_units"`
	// UnitPrice is the price of each unit under a fixed unit-price tier.
	UnitPrice *money.Money `json:"unit_price,omitempty"`
	// TotalPrice is the price of MinimumBaseUnits units together under a
	// fixed total-price tier.
	TotalPrice *money.Money `json:"total_price,omitempty"`
	// DiscountBasisPoints is the percentage taken off under a percentage
	// tier, in basis points (1500 is 15% off).
	DiscountBasisPoints *int64 `json:"discount_basis_points,omitempty"`
	// PromotionTotalPrice is what checkout charges for exactly
	// MinimumBaseUnits units of the display line's product under this tier
	// alone, rounded and taxed as checkout rounds and taxes. It is omitted
	// when checkout would not apply the tier to that line on its own, or when
	// the total could not be priced, such as a threshold that is not a whole
	// number of the line's packages.
	PromotionTotalPrice *money.Money `json:"promotion_total_price,omitempty"`
}
