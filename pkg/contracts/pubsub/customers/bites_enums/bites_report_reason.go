package bites_enums

// BitesReportReason is the posting rule a Bites post, comment or creator was
// reported for, or that staff found broken when taking a post down. Clients
// show their own localized label for each code.
type BitesReportReason string

const (
	// BitesReportReasonUnrelatedToFood means the content is not about food.
	BitesReportReasonUnrelatedToFood BitesReportReason = "unrelated_to_food"
	// BitesReportReasonPrivacyViolation means the content shows someone's
	// personal details, such as a face, an address or an order label.
	BitesReportReasonPrivacyViolation BitesReportReason = "privacy_violation"
	// BitesReportReasonCopyrightInfringement means the content uses someone
	// else's photo, text or brand without permission.
	BitesReportReasonCopyrightInfringement BitesReportReason = "copyright_infringement"
	// BitesReportReasonAdsOrPromotion means the content advertises or promotes
	// something, such as an outside shop or a link.
	BitesReportReasonAdsOrPromotion BitesReportReason = "ads_or_promotion"
	// BitesReportReasonLowEffortOrInaccurateRecipe means the post is low effort
	// or its recipe is wrong or misleading.
	BitesReportReasonLowEffortOrInaccurateRecipe BitesReportReason = "low_effort_or_inaccurate_recipe"
	// BitesReportReasonOther means a reason not listed; the reporter's note
	// explains it.
	BitesReportReasonOther BitesReportReason = "other"
)

// IsValid reports whether r is a known BitesReportReason.
func (r BitesReportReason) IsValid() bool {
	switch r {
	case BitesReportReasonUnrelatedToFood, BitesReportReasonPrivacyViolation,
		BitesReportReasonCopyrightInfringement, BitesReportReasonAdsOrPromotion,
		BitesReportReasonLowEffortOrInaccurateRecipe, BitesReportReasonOther:
		return true
	}
	return false
}

// String returns the wire value for r.
func (r BitesReportReason) String() string { return string(r) }
