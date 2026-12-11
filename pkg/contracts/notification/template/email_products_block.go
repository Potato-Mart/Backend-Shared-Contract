package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"

// EmailProductsBlock is the payload of a products email block: product cards
// that Notification resolves when it renders the email.
//
// Source decides which products appear:
//
//   - skus: SKUCodes lists 1 to 12 distinct product SKU codes, shown in that
//     order. Limit is not used.
//   - selection: SelectionSlug names a product selection; Limit (3, 6 or 9)
//     caps how many of its products are shown, in the selection's order.
//   - brand: BrandSlug names a brand; Limit (3, 6 or 9) caps how many of its
//     products are shown.
//
// Fields another source uses stay empty.
//
// Layout arranges the cards: grid (also when absent) shows rows of Columns
// cards, and Columns is 2 or 3; alternating shows one product per row with
// its image on alternate sides and its name beside it, and Columns is not
// used (0). ShowPrice prints each product's current retail price on its card. A product that cannot be
// shown when the email renders (for example, no longer sold in the
// recipient's market) is left out. Each card links to its product. The block
// has no translatable text: product names come from the catalogue in the
// recipient's language, and the payload is identical in every variant.
//
// Styles optionally sets the text style of each part of the cards.
type EmailProductsBlock struct {
	Source        template_enums.EmailProductsSource `json:"source"`
	SKUCodes      []string                           `json:"sku_codes,omitempty"`
	SelectionSlug string                             `json:"selection_slug,omitempty"`
	BrandSlug     string                             `json:"brand_slug,omitempty"`
	Columns       int                                `json:"columns"`
	Limit         int                                `json:"limit,omitempty"`
	ShowPrice     bool                               `json:"show_price"`
	Layout        template_enums.EmailProductsLayout `json:"layout,omitempty"`
	Styles        *EmailProductsStyles               `json:"styles,omitempty"`
}
