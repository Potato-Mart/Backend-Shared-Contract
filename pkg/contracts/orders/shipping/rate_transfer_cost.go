package shipping

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// RateTransferCost is the carrier's transfer charge for an order of n boxes:
//
//	n * per_box_fee * (1 + fuel_levy_basis_points / 10000)
//
// FuelLevyBasisPoints is from 0 to 10000 (1500 is a 15% levy). PerBoxFee
// excludes GST and uses the currency of the rate's Price.
type RateTransferCost struct {
	PerBoxFee           money.Money `json:"per_box_fee"`
	FuelLevyBasisPoints int         `json:"fuel_levy_basis_points"`
}
