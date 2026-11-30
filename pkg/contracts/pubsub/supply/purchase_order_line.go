package supply

// PurchaseOrderLine is one SKU line on a purchase order change. Units are base
// units; CartonSize is the base units per carton the line was ordered in.
type PurchaseOrderLine struct {
	SKUCode       string `json:"sku_code"`
	OrderedUnits  int64  `json:"ordered_units"`
	ReceivedUnits int64  `json:"received_units"`
	CartonSize    int64  `json:"units_per_carton,omitempty"`
}
