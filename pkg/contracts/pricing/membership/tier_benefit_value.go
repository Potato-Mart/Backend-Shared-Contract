package membership

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// TierBenefitValue carries exactly one value arm for a membership benefit.
//
// This type is deprecated with TierBenefit, its only user: Pricing's benefits
// are display text and carry no executable value.
type TierBenefitValue struct {
	Decimal string       `json:"decimal,omitempty"`
	Money   *money.Money `json:"money,omitempty"`
	Integer *int64       `json:"integer,omitempty"`
	Boolean *bool        `json:"boolean,omitempty"`
}
