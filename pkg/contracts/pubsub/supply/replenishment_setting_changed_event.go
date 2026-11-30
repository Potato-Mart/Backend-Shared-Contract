package supply

import (
	"time"
)

// ReplenishmentSettingChangedEvent is emitted on the stock-events topic
// (procurement.replenishment_setting_changed) when Supply changes how one SKU
// is reordered for one depot. AggregateID is "{sku_code}:{depot_code}".
// CartonSize and MinimumOrderQuantity are base units; TargetDays is the cover
// a reorder aims for and SecondDeliveryDays the days until the following
// delivery could arrive.
//
// Consumers apply the event only when Revision is newer than the setting
// revision they hold.
type ReplenishmentSettingChangedEvent struct {
	SKUCode              string    `json:"sku_code"`
	DepotCode            string    `json:"depot_code"`
	CartonSize           int64     `json:"units_per_carton,omitempty"`
	MinimumOrderQuantity int64     `json:"minimum_order_quantity,omitempty"`
	TargetDays           int       `json:"target_days,omitempty"`
	SecondDeliveryDays   int       `json:"second_delivery_days,omitempty"`
	Revision             int64     `json:"revision"`
	ChangedAt            time.Time `json:"changed_at"`
}
