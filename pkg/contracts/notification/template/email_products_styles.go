package template

// EmailProductsStyles sets the text style of each part of a product card.
// Link is the "shop now" link. An absent part keeps its default look.
type EmailProductsStyles struct {
	Brand *EmailTextStyle `json:"brand,omitempty"`
	Name  *EmailTextStyle `json:"name,omitempty"`
	Price *EmailTextStyle `json:"price,omitempty"`
	Link  *EmailTextStyle `json:"link,omitempty"`
}
