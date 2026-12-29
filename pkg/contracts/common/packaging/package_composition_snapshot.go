package packaging

// PackageCompositionSnapshot is the package-aware representation of a product
// quantity at a point in a sales or fulfilment workflow.
//
// Components is always present but may be null: Go encodes a composition that
// was never filled as {"total_base_units":0,"components":null}. Producers
// should send [] for an empty composition, and readers must treat null and []
// the same way.
type PackageCompositionSnapshot struct {
	TotalBaseUnits int64                      `json:"total_base_units"`
	Components     []PackageComponentSnapshot `json:"components"`
}
