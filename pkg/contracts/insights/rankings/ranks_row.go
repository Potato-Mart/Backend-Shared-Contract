package rankings

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/product"
)

// RanksRow is one product of the "ranks" projection: its seven-day rank in
// each of its categories and nothing else. CategoryRanks is never null; a
// product with no rank carries an empty list.
type RanksRow struct {
	SKUCode       string                      `json:"sku_code"`
	CategoryRanks []product.CategorySalesRank `json:"category_ranks"`
}
