package membership

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/membership/membership_enums"
)

// TierBenefit is one typed, localized membership tier benefit. Exactly one
// TierBenefitValue field is set for a given Kind; that invariant is enforced
// by the owning service, not the model.
//
// This type is deprecated and no service fills it. Pricing serves tier
// benefits as an ordered list of plain strings
// (GET /v1/storefront/membership/tiers). It stays only because removing it
// needs a major version; do not use it in new code.
type TierBenefit struct {
	BenefitKey  string                           `json:"benefit_key"`
	Kind        membership_enums.TierBenefitKind `json:"kind"`
	Title       []localization.LocalizedText     `json:"title,omitempty"`
	Description []localization.LocalizedText     `json:"description,omitempty"`
	Value       TierBenefitValue                 `json:"value"`
}
