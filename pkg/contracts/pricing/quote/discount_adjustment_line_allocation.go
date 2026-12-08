package quote

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// DiscountAdjustmentLineAllocation is the share of one order discount
// adjustment (OrderDiscountAdjustment) Pricing allocated to one priced line:
// the signed gross amount and its signed tax. Positive took off, negative
// added back. A removed line takes its share with it.
type DiscountAdjustmentLineAllocation struct {
	AdjustmentID   string      `json:"adjustment_id"`
	AllocatedGross money.Money `json:"allocated_gross"`
	AllocatedTax   money.Money `json:"allocated_tax"`
}
