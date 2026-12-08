package ads_enums

// AdPlatformObjectOutcome is what became of one platform object a draft
// submission created.
type AdPlatformObjectOutcome string

const (
	// AdPlatformObjectOutcomeCreated means the submission created the object
	// and did not remove it. It was created paused; whether it has been
	// resumed since is a delivery change, not part of this record.
	AdPlatformObjectOutcomeCreated AdPlatformObjectOutcome = "created"
	// AdPlatformObjectOutcomeDeleted means a later step failed and the object
	// was removed again.
	AdPlatformObjectOutcomeDeleted AdPlatformObjectOutcome = "deleted"
	// AdPlatformObjectOutcomeLeftPaused means a later step failed and the
	// object could not be removed, so it was left paused on the platform.
	AdPlatformObjectOutcomeLeftPaused AdPlatformObjectOutcome = "left_paused"
)

// IsValid reports whether o is a known AdPlatformObjectOutcome.
func (o AdPlatformObjectOutcome) IsValid() bool {
	switch o {
	case AdPlatformObjectOutcomeCreated, AdPlatformObjectOutcomeDeleted, AdPlatformObjectOutcomeLeftPaused:
		return true
	}
	return false
}

func (o AdPlatformObjectOutcome) String() string { return string(o) }
