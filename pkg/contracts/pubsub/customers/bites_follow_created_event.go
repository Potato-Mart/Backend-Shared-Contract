package customers

import "time"

// BitesFollowCreatedEvent is emitted on the bites-events topic
// (bites.follow_created) when one customer starts following another.
// AggregateID is the creator's customer number, and the creator is the person
// to notify. The same follower can unfollow and follow again, so a consumer
// that notifies or counts progress dedupes on the follower and creator pair.
// It carries no nickname or contact details.
type BitesFollowCreatedEvent struct {
	FollowerCustomerNumber string    `json:"follower_customer_number"`
	CreatorCustomerNumber  string    `json:"creator_customer_number"`
	OccurredAt             time.Time `json:"occurred_at"`
}
