package customers

import "time"

// BitesShareOpenedEvent is emitted on the bites-events topic
// (bites.share_opened) with the aggregated opens of one shared Bites link. It
// is not one event per open. AggregateID is the share ID. Exactly one of
// PostID and RecipeID is set; CreatorCustomerNumber is the post's creator and
// is empty for a recipe.
//
// OpenCount is the opens added since the share's previous event and
// TotalOpenCount is the share's running total. TotalOpenCount only grows, so a
// consumer that keeps the highest total it has seen is safe against redelivery
// and reordering. Nothing about the people who opened the link is included.
type BitesShareOpenedEvent struct {
	ShareID               string    `json:"share_id"`
	SharerCustomerNumber  string    `json:"sharer_customer_number"`
	PostID                string    `json:"post_id,omitempty"`
	RecipeID              string    `json:"recipe_id,omitempty"`
	CreatorCustomerNumber string    `json:"creator_customer_number,omitempty"`
	OpenCount             int64     `json:"open_count"`
	TotalOpenCount        int64     `json:"total_open_count"`
	OccurredAt            time.Time `json:"occurred_at"`
}
