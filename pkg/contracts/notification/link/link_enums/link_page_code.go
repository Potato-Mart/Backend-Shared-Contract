package link_enums

// LinkPageCode names a fixed storefront page a page link target opens.
// Category opens one category, named by the target's ref.
type LinkPageCode string

const (
	LinkPageCodeHome      LinkPageCode = "home"
	LinkPageCodeCart      LinkPageCode = "cart"
	LinkPageCodeOrders    LinkPageCode = "orders"
	LinkPageCodeGiftCards LinkPageCode = "gift_cards"
	LinkPageCodePoints    LinkPageCode = "points"
	LinkPageCodeCategory  LinkPageCode = "category"
)

// IsValid reports whether the value is a supported LinkPageCode.
func (v LinkPageCode) IsValid() bool {
	switch v {
	case LinkPageCodeHome, LinkPageCodeCart, LinkPageCodeOrders, LinkPageCodeGiftCards,
		LinkPageCodePoints, LinkPageCodeCategory:
		return true
	}
	return false
}

// String returns the wire value.
func (v LinkPageCode) String() string { return string(v) }
