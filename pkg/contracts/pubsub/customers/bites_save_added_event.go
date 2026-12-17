package customers

import "time"

// BitesSaveAddedEvent is emitted on the bites-events topic (bites.save_added)
// when a customer saves a Bites post or recipe to a collection. Exactly one of
// PostID and RecipeID is set, and it is the AggregateID.
// CreatorCustomerNumber is the post's creator and is empty for a recipe, which
// staff publish. Saving the same item to a second collection, or again after
// removing it, can repeat the fact, so a consumer that counts progress dedupes
// on the customer and the item. Collection names are never included.
type BitesSaveAddedEvent struct {
	CustomerNumber        string    `json:"customer_number"`
	PostID                string    `json:"post_id,omitempty"`
	RecipeID              string    `json:"recipe_id,omitempty"`
	CreatorCustomerNumber string    `json:"creator_customer_number,omitempty"`
	OccurredAt            time.Time `json:"occurred_at"`
}
