package rankings

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/product"
)

// RankingRow is one product in a storefront sales ranking. Rank is its
// 1-based position in the complete ordering (ranks are contiguous across
// pages). SalesPerformance carries the sales windows the ranking was ordered
// by; storefront clients read last_7_days.net_units. Insights may add
// further sales fields, which consumers ignore.
type RankingRow struct {
	SKUCode          string                         `json:"sku_code"`
	MarketCode       string                         `json:"market_code"`
	Rank             int                            `json:"rank"`
	SalesPerformance *product.SalesPerformanceStats `json:"sales_performance,omitempty"`
}
