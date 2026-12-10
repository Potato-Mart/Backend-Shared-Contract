package shipping

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// RateDeliveryCost is the carrier's delivery charge for an order of n boxes:
//
//	base_fee + max(0, n - included_boxes) * extra_box_fee
//
// IncludedBoxes is at least 1. Amounts exclude GST and use the currency of
// the rate's Price.
type RateDeliveryCost struct {
	BaseFee       money.Money `json:"base_fee"`
	IncludedBoxes int         `json:"included_boxes"`
	ExtraBoxFee   money.Money `json:"extra_box_fee"`
}
