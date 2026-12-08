package warehouse

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse/warehouse_enums"

// StockCountRequestLine is one counted grain of a stock count request: a
// product and package at the location, with its date mark (CASE locations)
// or lot when the count names one. Quantities are base units. Result is
// PENDING until the request is decided; a REFUSED line carries
// RefusalReason, and an APPLIED line carries AppliedBaseUnits, the signed
// difference actually applied to stock.
type StockCountRequestLine struct {
	SKUCode           string                                       `json:"sku_code"`
	PackageCode       string                                       `json:"package_code"`
	DateMark          *InventoryDateMark                           `json:"date_mark,omitempty"`
	LotID             string                                       `json:"lot_id,omitempty"`
	ExpectedBaseUnits int64                                        `json:"expected_base_units"`
	CountedBaseUnits  int64                                        `json:"counted_base_units"`
	Result            warehouse_enums.StockCountRequestLineOutcome `json:"result"`
	RefusalReason     string                                       `json:"refusal_reason,omitempty"`
	AppliedBaseUnits  *int64                                       `json:"applied_base_units,omitempty"`
}
