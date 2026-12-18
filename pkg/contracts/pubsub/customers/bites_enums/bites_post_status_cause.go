package bites_enums

// BitesPostStatusCause is why a published Bites post changed status. It lets
// consumers tell a customer's own deletion from a staff takedown without
// reading moderation records. It says nothing about who acted.
type BitesPostStatusCause string

const (
	// BitesPostStatusCauseCustomerDeletionRequest means staff approved the
	// creator's request to delete their own post. The status is DELETED.
	BitesPostStatusCauseCustomerDeletionRequest BitesPostStatusCause = "customer_deletion_request"
	// BitesPostStatusCauseStaffViolationTakedown means staff removed the post
	// for breaking the posting rules. The status is HIDDEN or DELETED, and the
	// event's violation reason says which rule.
	BitesPostStatusCauseStaffViolationTakedown BitesPostStatusCause = "staff_violation_takedown"
	// BitesPostStatusCauseStaffHidden means staff hid the post without a
	// violation finding. The status is HIDDEN.
	BitesPostStatusCauseStaffHidden BitesPostStatusCause = "staff_hidden"
	// BitesPostStatusCauseStaffRestored means staff showed a hidden post
	// again, for example after a review or a rejected deletion request. The
	// status is PUBLIC.
	BitesPostStatusCauseStaffRestored BitesPostStatusCause = "staff_restored"
	// BitesPostStatusCauseReportsAutoHidden means customer reports reached the
	// threshold and the post was hidden until staff review it. The status is
	// HIDDEN.
	BitesPostStatusCauseReportsAutoHidden BitesPostStatusCause = "reports_auto_hidden"
	// BitesPostStatusCauseProfileHidden means the creator's profile was hidden,
	// so the post is hidden with it. The status is HIDDEN.
	BitesPostStatusCauseProfileHidden BitesPostStatusCause = "profile_hidden"
	// BitesPostStatusCauseProfileShown means the creator's profile was shown
	// again, so the post is shown with it. The status is PUBLIC.
	BitesPostStatusCauseProfileShown BitesPostStatusCause = "profile_shown"
	// BitesPostStatusCauseContentCheck means the automatic content check
	// changed the status, such as holding an edited post for staff review.
	BitesPostStatusCauseContentCheck BitesPostStatusCause = "content_check"
)

// IsValid reports whether c is a known BitesPostStatusCause. An empty cause is
// not valid: it means the emitter predates causes or did not know one.
func (c BitesPostStatusCause) IsValid() bool {
	switch c {
	case BitesPostStatusCauseCustomerDeletionRequest, BitesPostStatusCauseStaffViolationTakedown,
		BitesPostStatusCauseStaffHidden, BitesPostStatusCauseStaffRestored,
		BitesPostStatusCauseReportsAutoHidden, BitesPostStatusCauseProfileHidden,
		BitesPostStatusCauseProfileShown, BitesPostStatusCauseContentCheck:
		return true
	}
	return false
}

// String returns the wire value for c.
func (c BitesPostStatusCause) String() string { return string(c) }
