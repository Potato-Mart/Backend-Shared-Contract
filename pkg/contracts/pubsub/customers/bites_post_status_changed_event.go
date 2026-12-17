package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers/bites_enums"
)

// BitesPostStatusChangedEvent is emitted on the bites-events topic
// (bites.post_status_changed) when a published Bites post is hidden, shown
// again or deleted, whoever caused it. AggregateID is the post ID. The first
// publication is announced by bites.post_published instead.
//
// Consumers stop showing a post whose Status is not PUBLIC, treat a status
// they do not know as HIDDEN, and apply the event only when OccurredAt is
// later than the status they hold. The event can arrive before
// bites.post_published. It names no customer and gives no reason.
type BitesPostStatusChangedEvent struct {
	PostID     string                      `json:"post_id"`
	Status     bites_enums.BitesPostStatus `json:"status"`
	OccurredAt time.Time                   `json:"occurred_at"`
}
