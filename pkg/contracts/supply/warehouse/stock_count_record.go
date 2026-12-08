package warehouse

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse/warehouse_enums"
)

// StockCountRecord is the history entry of one confirmed count of a product
// and package at a stock location, written whether or not the count found a
// difference. Matched is true when the counted base units equal the expected
// ones. Source says what produced it; RequestID names the stock count request
// and CountID the applied location count, when there is one. DateMark names
// the date-mark line counted at a CASE location.
type StockCountRecord struct {
	ID                string                                 `json:"id"`
	DepotCode         string                                 `json:"depot_code"`
	LocationCode      string                                 `json:"location_code"`
	SKUCode           string                                 `json:"sku_code"`
	PackageCode       string                                 `json:"package_code"`
	DateMark          *InventoryDateMark                     `json:"date_mark,omitempty"`
	CountedAt         time.Time                              `json:"counted_at"`
	CountedBy         string                                 `json:"counted_by"`
	Matched           bool                                   `json:"matched"`
	ExpectedBaseUnits int64                                  `json:"expected_base_units"`
	CountedBaseUnits  int64                                  `json:"counted_base_units"`
	Source            warehouse_enums.StockCountRecordSource `json:"source"`
	RequestID         string                                 `json:"request_id,omitempty"`
	CountID           string                                 `json:"count_id,omitempty"`
}
