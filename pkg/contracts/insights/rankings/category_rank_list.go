package rankings

import (
	"time"
)

// CategoryRankList is every category's top products in one market, from one
// published generation. AsOf is the Orders cut-off of that generation and
// Generation names its category ranks (Insights serves it as the ETag).
// Items are ordered by category code, then rank.
type CategoryRankList struct {
	MarketCode string              `json:"market_code"`
	AsOf       time.Time           `json:"as_of"`
	Generation string              `json:"generation"`
	Items      []CategoryRankEntry `json:"items"`
}
