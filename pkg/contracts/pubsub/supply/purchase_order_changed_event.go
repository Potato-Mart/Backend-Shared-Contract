package supply

import (
	"time"
)

// PurchaseOrderChangedEvent is emitted on the stock-events topic
// (procurement.purchase_order_changed) when Supply creates a purchase order or
// changes its status, expected arrival or lines. AggregateID is the purchase
// order number. Lines is the full current line set, not a delta.
//
// Consumers apply the event only when Revision is newer than the purchase
// order revision they hold.
type PurchaseOrderChangedEvent struct {
	PurchaseOrderNumber string              `json:"purchase_order_number"`
	SupplierCode        string              `json:"supplier_code"`
	DepotCode           string              `json:"depot_code"`
	Status              string              `json:"status"`
	ExpectedAt          *time.Time          `json:"expected_at,omitempty"`
	Lines               []PurchaseOrderLine `json:"lines,omitempty"`
	Revision            int64               `json:"revision"`
	ChangedAt           time.Time           `json:"changed_at"`
}
