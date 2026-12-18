package courier

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/courier/courier_enums"

// DeliveryCompanyRef is a customer-safe identity/display snapshot. Code is the
// stable company key and sole public company identity. Name is display-only and
// must never be used as a key.
// Revision freezes the company's configuration used for a selection or booking.
// FleetType freezes whether the company was our own fleet or an outsourced
// courier when the snapshot was taken. It is set only when the company had an
// explicit fleet type; empty means nothing was frozen (older snapshots, or a
// company whose type was never set), so readers use the company's current
// fleet type, where an unset type reads as own_fleet.
type DeliveryCompanyRef struct {
	Code      string                          `json:"code"`
	Name      string                          `json:"name"`
	Revision  int64                           `json:"revision"`
	FleetType courier_enums.DeliveryFleetType `json:"fleet_type,omitempty"`
}
