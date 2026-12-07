package rankings

import (
	"time"
)

// RankingList is one page of a storefront sales ranking (top picks or a
// category's ranking). Generation names the Orders sales generation and
// RankingGeneration the immutable ordering; a client pages one ordering by
// sending ranking_generation back and restarts from page 1 when Insights
// answers that it changed. Total counts every ranked row, not just this page.
type RankingList struct {
	Generation            string       `json:"generation"`
	CatalogueGeneration   string       `json:"catalogue_generation"`
	PricingGeneration     string       `json:"pricing_generation"`
	RankingGeneration     string       `json:"ranking_generation"`
	AsOf                  time.Time    `json:"as_of"`
	Stale                 bool         `json:"stale"`
	ChannelSplitAvailable bool         `json:"channel_split_available"`
	Timezone              string       `json:"timezone"`
	MarketCode            string       `json:"market_code"`
	Total                 int          `json:"total"`
	Page                  int          `json:"page"`
	PageSize              int          `json:"page_size"`
	Items                 []RankingRow `json:"items"`
}
