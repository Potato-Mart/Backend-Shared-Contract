package enums_test

import (
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/promotion/promotion_enums"
)

func TestPromotionEnumsValidateKnownValues(t *testing.T) {
	assertStringEnums(t, []enumCase{
		{name: "promotion_enums.PromotionStatus", valid: []stringEnum{promotion_enums.PromotionStatusDraft, promotion_enums.PromotionStatusActive, promotion_enums.PromotionStatusInactive, promotion_enums.PromotionStatusArchived}, invalid: promotion_enums.PromotionStatus("__invalid__")},
		{name: "promotion_enums.PromotionMatchMode", valid: []stringEnum{promotion_enums.PromotionMatchModeAll, promotion_enums.PromotionMatchModeAny}, invalid: promotion_enums.PromotionMatchMode("__invalid__")},
		{name: "promotion_enums.PointsMultiplierMode", valid: []stringEnum{promotion_enums.PointsMultiplierModeMultiplyTier, promotion_enums.PointsMultiplierModeCampaignOnly}, invalid: promotion_enums.PointsMultiplierMode("__invalid__")},
		{name: "promotion_enums.PromotionProgressStatus", valid: []stringEnum{promotion_enums.PromotionProgressStatusApplied, promotion_enums.PromotionProgressStatusNear, promotion_enums.PromotionProgressStatusOpen}, invalid: promotion_enums.PromotionProgressStatus("__invalid__")},
	})
}
