package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers/bites_enums"
)

// BitesRecipeUpdatedEvent is emitted on the bites-events topic
// (bites.recipe_updated) with the whole current state of a staff-written Bites
// recipe that has been public at least once: each time it is published
// (the first time as well, next to bites.recipe_published), each time it is
// changed, public or not, and when it is unpublished. A recipe that was never
// public sends nothing, and only such a recipe can be deleted.
//
// AggregateID is the recipe ID. Revision is the recipe's revision after the
// change and grows with every change, so the recipe ID and Revision are the
// dedupe key. Events can arrive in any order: a consumer keeps the event with
// the highest Revision it has seen for a recipe and ignores older ones.
// SKUCodes is the complete current ingredient list, each product once, in the
// order staff gave it; it replaces any list held before, including the one in
// bites.recipe_published. Consumers treat a recipe whose Status is not PUBLIC,
// or is a status they do not know, as not shown. Recipes are not scoped to a
// market. The event names no customer or staff member and carries no recipe
// text.
type BitesRecipeUpdatedEvent struct {
	RecipeID      string                        `json:"recipe_id"`
	Revision      int64                         `json:"revision"`
	Status        bites_enums.BitesRecipeStatus `json:"status"`
	SKUCodes      []string                      `json:"sku_codes"`
	CampaignCodes []string                      `json:"campaign_codes,omitempty"`
	OccurredAt    time.Time                     `json:"occurred_at"`
}
