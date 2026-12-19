package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers/bites_enums"
)

// BitesDeletionRequestDecidedEvent is emitted on the bites-events topic
// (bites.deletion_request_decided) when staff approve or reject a creator's
// request to delete their own Bites post, at the moment of the decision.
// AggregateID is the post ID.
//
// It is sent for a rejection even when the post is not shown again yet because
// another review still holds it, so a consumer that tells the creator about
// the decision reads this event, not bites.post_status_changed. A post has at
// most one open deletion request, so the post ID and OccurredAt are the dedupe
// key. CreatorCustomerNumber is the post's creator, the only customer the
// decision concerns. The event names no staff member and carries no free text
// such as the creator's reason.
type BitesDeletionRequestDecidedEvent struct {
	PostID                string                                  `json:"post_id"`
	CreatorCustomerNumber string                                  `json:"creator_customer_number"`
	Outcome               bites_enums.BitesDeletionRequestOutcome `json:"outcome"`
	OccurredAt            time.Time                               `json:"occurred_at"`
}
