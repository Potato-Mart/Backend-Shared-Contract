package ledger

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/promotion/promotion_enums"
)

// PointCampaignApplication freezes the points campaign that set the rate of one
// order's earned points: a promotion of kind membership_points_multiplier.
// Later changes to the campaign, the member's tier or the order's refunds do
// not rewrite it.
//
// The multipliers are exact decimal strings such as "1.5" or "2", without
// trailing zeros or an exponent. FinalMultiplier is the rate the points were
// calculated at, after Mode combined the other two, and before the reduction a
// late claim of the order can take.
type PointCampaignApplication struct {
	PromotionID       string `json:"promotion_id"`
	PromotionRevision int64  `json:"promotion_revision"`
	// Names are the campaign's names when it was applied, omitted when it had
	// none.
	Names              []localization.LocalizedName         `json:"names,omitempty"`
	Mode               promotion_enums.PointsMultiplierMode `json:"mode"`
	TierMultiplier     string                               `json:"tier_multiplier"`
	CampaignMultiplier string                               `json:"campaign_multiplier"`
	FinalMultiplier    string                               `json:"final_multiplier"`
}
