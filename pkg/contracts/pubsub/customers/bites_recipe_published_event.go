package customers

import "time"

// BitesRecipePublishedEvent is emitted on the bites-events topic
// (bites.recipe_published) the first time a staff-written Bites recipe becomes
// public. AggregateID is the recipe ID, which is also the dedupe key. SKUCodes
// are the recipe's ingredient products and CampaignCodes the campaigns it
// links to. It names no customer or staff member and carries no recipe text.
// Later changes, and the first publication too, are bites.recipe_updated,
// which carries the current ingredients.
type BitesRecipePublishedEvent struct {
	RecipeID      string    `json:"recipe_id"`
	SKUCodes      []string  `json:"sku_codes,omitempty"`
	CampaignCodes []string  `json:"campaign_codes,omitempty"`
	OccurredAt    time.Time `json:"occurred_at"`
}
