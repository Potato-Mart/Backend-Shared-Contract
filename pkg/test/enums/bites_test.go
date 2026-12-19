package enums_test

import (
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers/bites_enums"
)

func TestBitesEnums(t *testing.T) {
	assertStringEnums(t, []enumCase{
		{
			name:    "bites_enums.BitesPostStatus",
			valid:   []stringEnum{bites_enums.BitesPostStatusPublic, bites_enums.BitesPostStatusHidden, bites_enums.BitesPostStatusDeleted},
			invalid: bites_enums.BitesPostStatus("__invalid__"),
		},
		{
			name:    "bites_enums.BitesRecipeStatus",
			valid:   []stringEnum{bites_enums.BitesRecipeStatusPublic, bites_enums.BitesRecipeStatusUnpublished},
			invalid: bites_enums.BitesRecipeStatus("__invalid__"),
		},
		{
			name: "bites_enums.BitesPostStatusCause",
			valid: []stringEnum{
				bites_enums.BitesPostStatusCauseCustomerDeletionRequest, bites_enums.BitesPostStatusCauseStaffViolationTakedown,
				bites_enums.BitesPostStatusCauseStaffHidden, bites_enums.BitesPostStatusCauseStaffRestored,
				bites_enums.BitesPostStatusCauseReportsAutoHidden, bites_enums.BitesPostStatusCauseProfileHidden,
				bites_enums.BitesPostStatusCauseProfileShown, bites_enums.BitesPostStatusCauseContentCheck,
			},
			invalid: bites_enums.BitesPostStatusCause("__invalid__"),
		},
		{
			name: "bites_enums.BitesReportReason",
			valid: []stringEnum{
				bites_enums.BitesReportReasonUnrelatedToFood, bites_enums.BitesReportReasonPrivacyViolation,
				bites_enums.BitesReportReasonCopyrightInfringement, bites_enums.BitesReportReasonAdsOrPromotion,
				bites_enums.BitesReportReasonLowEffortOrInaccurateRecipe, bites_enums.BitesReportReasonOther,
			},
			invalid: bites_enums.BitesReportReason("__invalid__"),
		},
		{
			name: "bites_enums.BitesDeletionRequestOutcome",
			valid: []stringEnum{
				bites_enums.BitesDeletionRequestOutcomeApproved, bites_enums.BitesDeletionRequestOutcomeRejected,
			},
			invalid: bites_enums.BitesDeletionRequestOutcome("__invalid__"),
		},
	})
}

func TestBitesCauseAndReasonWireValuesAreStable(t *testing.T) {
	if bites_enums.BitesPostStatusCause("").IsValid() {
		t.Fatal("an empty cause must not validate; it means the emitter knew no cause")
	}
	if bites_enums.BitesReportReason("").IsValid() {
		t.Fatal("an empty report reason must not validate")
	}
	for value, want := range map[stringEnum]string{
		bites_enums.BitesPostStatusCauseCustomerDeletionRequest:  "customer_deletion_request",
		bites_enums.BitesPostStatusCauseStaffViolationTakedown:   "staff_violation_takedown",
		bites_enums.BitesPostStatusCauseStaffHidden:              "staff_hidden",
		bites_enums.BitesPostStatusCauseStaffRestored:            "staff_restored",
		bites_enums.BitesPostStatusCauseReportsAutoHidden:        "reports_auto_hidden",
		bites_enums.BitesPostStatusCauseProfileHidden:            "profile_hidden",
		bites_enums.BitesPostStatusCauseProfileShown:             "profile_shown",
		bites_enums.BitesPostStatusCauseContentCheck:             "content_check",
		bites_enums.BitesReportReasonUnrelatedToFood:             "unrelated_to_food",
		bites_enums.BitesReportReasonPrivacyViolation:            "privacy_violation",
		bites_enums.BitesReportReasonCopyrightInfringement:       "copyright_infringement",
		bites_enums.BitesReportReasonAdsOrPromotion:              "ads_or_promotion",
		bites_enums.BitesReportReasonLowEffortOrInaccurateRecipe: "low_effort_or_inaccurate_recipe",
		bites_enums.BitesReportReasonOther:                       "other",
	} {
		if got := value.String(); got != want {
			t.Errorf("%T wire value = %q, want %q", value, got, want)
		}
	}
}
