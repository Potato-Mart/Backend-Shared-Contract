package supply

import (
	"time"
)

// SearchFact is Supply's immutable analytical fact for one storefront search
// (analytics.search_fact on search-events). Query is the text the shopper
// typed, trimmed to at most 64 characters, and NormalisedQuery its lowercased,
// whitespace-collapsed form used for grouping. ClickedSKU and Position, the
// 1-based result position, are set when the shopper opened a result. Channel
// is web, ios or android.
//
// AnonymousIDHash is a salted hash of the client's anonymous id, never the id
// itself. RetailCustomerNumber is set only for a signed-in customer; a
// consumer uses it for personalisation only while that customer's
// personalisation consent is granted. The same FactID always carries the same
// content.
type SearchFact struct {
	FactID               string    `json:"fact_id"`
	Query                string    `json:"query"`
	NormalisedQuery      string    `json:"normalised_query"`
	ResultCount          int       `json:"result_count"`
	ClickedSKU           string    `json:"clicked_sku_code,omitempty"`
	Position             int       `json:"position,omitempty"`
	Locale               string    `json:"locale,omitempty"`
	MarketCode           string    `json:"market_code,omitempty"`
	Channel              string    `json:"channel,omitempty"`
	AnonymousIDHash      string    `json:"anonymous_id_hash,omitempty"`
	RetailCustomerNumber string    `json:"retail_customer_number,omitempty"`
	FactOccurredAt       time.Time `json:"fact_occurred_at"`
}
