package rankings

// CategoryRankEntry is one product's rank in one of its categories by net
// units in the last seven full days. A product in several categories has one
// entry per category.
type CategoryRankEntry struct {
	SKUCode      string `json:"sku_code"`
	CategoryCode string `json:"category_code"`
	Rank         int    `json:"rank"`
}
