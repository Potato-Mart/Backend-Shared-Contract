package supply

import (
	"time"
)

// SupplierChangedEvent is emitted on the stock-events topic
// (procurement.supplier_changed) when Supply creates a supplier or changes its
// name, status, freight mode or lead time. AggregateID is the supplier code.
// FreightMode is the supplier freight mode code (SEA, AIR, LOCAL or MIXED) and
// LeadTimeDays the order-to-arrival lead time in days.
//
// Consumers apply the event only when Revision is newer than the supplier
// revision they hold.
type SupplierChangedEvent struct {
	SupplierCode string    `json:"supplier_code"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	FreightMode  string    `json:"freight_mode,omitempty"`
	LeadTimeDays int       `json:"lead_time_days"`
	Revision     int64     `json:"revision"`
	ChangedAt    time.Time `json:"changed_at"`
}
