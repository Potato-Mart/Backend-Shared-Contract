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
// bites.post_published. CreatorCustomerNumber, when present, is the post's
// creator, so a consumer can tell the creator what happened to their post; it
// names no other customer and no staff member, and carries no free text.
type BitesPostStatusChangedEvent struct {
	PostID string                      `json:"post_id"`
	Status bites_enums.BitesPostStatus `json:"status"`
	// Cause is why the status changed:
	//   - customer_deletion_request: staff approved the creator's own deletion
	//     request (DELETED). The creator keeps what the post earned.
	//   - staff_violation_takedown: staff removed the post for breaking the
	//     posting rules (HIDDEN or DELETED); ViolationReason names the rule.
	//     Pricing reverses the post's Star Points award on this cause only.
	//   - staff_hidden: staff hid the post without a violation finding.
	//   - staff_restored: staff showed a hidden post again (PUBLIC).
	//   - reports_auto_hidden: customer reports hid the post until staff review.
	//   - profile_hidden / profile_shown: the post followed its creator's
	//     profile being hidden or shown again.
	//   - content_check: the automatic content check changed the status.
	// Empty means the emitter predates v53.91.0 or knew no cause: consumers
	// must not infer one, and a cause they do not know is treated like empty.
	Cause bites_enums.BitesPostStatusCause `json:"cause,omitempty"`
	// ViolationReason is the posting rule staff found broken. It is set only
	// with Cause staff_violation_takedown, and may be empty even then.
	ViolationReason bites_enums.BitesReportReason `json:"violation_reason,omitempty"`
	// CreatorCustomerNumber is the post's creator. Emitters from v53.92.0 set
	// it; it is empty from older emitters, and a consumer that needs it then
	// does without.
	CreatorCustomerNumber string    `json:"creator_customer_number,omitempty"`
	OccurredAt            time.Time `json:"occurred_at"`
}
