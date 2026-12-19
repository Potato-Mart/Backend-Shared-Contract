package bites_enums

// BitesDeletionRequestOutcome is staff's decision on a creator's request to
// delete their own Bites post.
type BitesDeletionRequestOutcome string

const (
	// BitesDeletionRequestOutcomeApproved means staff approved the request and
	// the post is deleted.
	BitesDeletionRequestOutcomeApproved BitesDeletionRequestOutcome = "approved"
	// BitesDeletionRequestOutcomeRejected means staff rejected the request and
	// the post stays. It is shown again unless another review still holds it.
	BitesDeletionRequestOutcomeRejected BitesDeletionRequestOutcome = "rejected"
)

// IsValid reports whether o is a known BitesDeletionRequestOutcome.
func (o BitesDeletionRequestOutcome) IsValid() bool {
	switch o {
	case BitesDeletionRequestOutcomeApproved, BitesDeletionRequestOutcomeRejected:
		return true
	}
	return false
}

// String returns the wire value for o.
func (o BitesDeletionRequestOutcome) String() string { return string(o) }
