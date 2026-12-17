package pricing

import "time"

// UploadCreditGrantedEvent is task.upload_credit_granted event_version v1,
// published by Pricing on storefront-events when a task reward grants Bites
// upload credits. AggregateID is the CustomerNumber. Customers owns the credit
// balance: it adds Credits once per AwardID and sets their expiry from
// OccurredAt. The same grant is also announced as a PAID task.reward_changed
// for the customer's notification, which must not add credits.
type UploadCreditGrantedEvent struct {
	// AwardID is deterministic and equals the TaskRewardChangedEvent AwardID
	// of the same reward. It is the dedupe key.
	AwardID        string `json:"award_id"`
	CustomerNumber string `json:"customer_number"`
	// Credits is the number of uploads granted, always positive.
	Credits    int64     `json:"credits"`
	OccurredAt time.Time `json:"occurred_at"`
}
