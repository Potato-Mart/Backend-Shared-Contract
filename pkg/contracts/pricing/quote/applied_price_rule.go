package quote

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"time"
)

// AppliedPriceRule is one frozen rule outcome. Kind is an open string so new
// commercial mechanics do not require a contract major bump; current values
// include group_15, group_20, expiry_20, expiry_bogo, damage_tier_30,
// damage_tier_50, damage_tier_80, custom_pos, quick_sale, and
// "promotion:" followed by the promotion kind (not the promotion id), for
// example promotion:product_discount. Exclusive rules never stack with each
// other or with ordinary promotions.
//
// RuleID and RuleRevision are absent when the rule has none: custom_pos, for
// example, has no revision. A promotion rule on an accepted quote always
// carries both, the promotion id and a revision of at least 1, because Orders
// refuses a quote without them. A reader that only displays a rule still
// accepts either being absent, and ignores a Kind it does not know.
type AppliedPriceRule struct {
	Kind         string `json:"kind"`
	RuleID       string `json:"rule_id,omitempty"`
	RuleRevision int64  `json:"rule_revision,omitempty"`
	Exclusive    bool   `json:"exclusive"`
	// FactorNumerator over FactorDenominator is the exact multiplier the
	// rule applied, for example 85/100 for group_15 or 8/10 for
	// damage_tier_30. Both are absent for a rule that is not one exact factor.
	FactorNumerator   int64       `json:"factor_numerator,omitempty"`
	FactorDenominator int64       `json:"factor_denominator,omitempty"`
	AmountBefore      money.Money `json:"amount_before"`
	AmountAfter       money.Money `json:"amount_after"`
	// ChargeableBaseUnits records how many base units the rule charged for,
	// which differs from the reserved quantity under a buy-one-get-one
	// expiry mechanic.
	ChargeableBaseUnits int64     `json:"chargeable_base_units,omitempty"`
	Reason              string    `json:"reason,omitempty"`
	AppliedAt           time.Time `json:"applied_at"`
}
