package rankings

import (
	"time"
)

// RanksList is the "ranks" projection of a storefront ranking page: the same
// paging fields as RankingList with each row reduced to its category ranks.
type RanksList struct {
	AsOf              time.Time  `json:"as_of"`
	Timezone          string     `json:"timezone"`
	MarketCode        string     `json:"market_code"`
	RankingGeneration string     `json:"ranking_generation"`
	Total             int        `json:"total"`
	Page              int        `json:"page"`
	PageSize          int        `json:"page_size"`
	Items             []RanksRow `json:"items"`
}
