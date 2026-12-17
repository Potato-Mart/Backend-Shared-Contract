package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
)

// BitesPostPublishedEvent is emitted on the bites-events topic
// (bites.post_published) the first time a customer's Bites post becomes
// public, after its content checks. AggregateID is the post ID. It is not
// repeated when a hidden post is shown again, so PostID is the dedupe key for
// follower notifications and task progress.
//
// It carries ids, codes and timestamps only: no caption, nickname, photo
// address or contact details. Consumers read display data from Customers.
type BitesPostPublishedEvent struct {
	PostID                string `json:"post_id"`
	CreatorCustomerNumber string `json:"creator_customer_number"`
	// SKUCodes are the products tagged on the post, used for category and
	// brand affinity.
	SKUCodes []string `json:"sku_codes,omitempty"`
	// Locale is the language the post was written in, such as "zh-TW". Empty
	// means Customers does not know it.
	Locale string `json:"locale,omitempty"`
	// MarketCode and CountryCode are the creator's market when the post was
	// published. Empty values provide no geographic evidence.
	MarketCode  string                `json:"market_code,omitempty"`
	CountryCode geography.CountryCode `json:"country_code,omitempty"`
	OccurredAt  time.Time             `json:"occurred_at"`
}
