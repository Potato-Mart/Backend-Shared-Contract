package membership_enums

// TierBenefitKind classifies a typed membership tier benefit.
//
// This enum is deprecated with TierBenefit, its only user: Pricing's benefits
// are display text and carry no kind.
type TierBenefitKind string

const (
	TierBenefitKindQualifyingSpend  TierBenefitKind = "qualifying_spend"
	TierBenefitKindPointsMultiplier TierBenefitKind = "points_multiplier"
)

func (k TierBenefitKind) IsValid() bool {
	switch k {
	case TierBenefitKindQualifyingSpend, TierBenefitKindPointsMultiplier:
		return true
	}
	return false
}
func (k TierBenefitKind) String() string { return string(k) }
