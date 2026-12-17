package insights

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/temporal"
)

// BitesDailyViewThresholdReachedEvent is emitted by Insights on the
// bites-events topic (bites.daily_view_threshold_reached) when the number of
// Bites photos a customer has viewed in one business day first reaches
// Threshold. AggregateID is the customer number.
//
// Each threshold is crossed at most once per customer and business day, so
// customer, business date and threshold together are the dedupe key. Pricing
// applies it to view tasks. It lists no posts and no viewing history.
type BitesDailyViewThresholdReachedEvent struct {
	CustomerNumber string `json:"customer_number"`
	// BusinessDate is the Melbourne calendar day the views were counted for.
	BusinessDate temporal.Date `json:"business_date"`
	// Threshold is the configured number of photos that was reached.
	Threshold int64 `json:"threshold"`
	// ViewCount is the day's photo count when the threshold was reached, at
	// least Threshold.
	ViewCount  int64     `json:"view_count"`
	OccurredAt time.Time `json:"occurred_at"`
}
