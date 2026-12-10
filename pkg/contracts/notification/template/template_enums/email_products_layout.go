package template_enums

// EmailProductsLayout arranges the cards of a products email block. grid is
// rows of Columns cards; alternating is one product per row with its image
// on alternate sides and its name (and price, when shown) beside it. An
// absent value means grid.
type EmailProductsLayout string

const (
	EmailProductsLayoutGrid        EmailProductsLayout = "grid"
	EmailProductsLayoutAlternating EmailProductsLayout = "alternating"
)

// IsValid reports whether the value is a supported EmailProductsLayout.
func (v EmailProductsLayout) IsValid() bool {
	switch v {
	case EmailProductsLayoutGrid, EmailProductsLayoutAlternating:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailProductsLayout) String() string { return string(v) }
