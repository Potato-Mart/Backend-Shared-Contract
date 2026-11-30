package commerce_enums

// PricePolicy records what happened to a recorded price when a line, refund
// line or package price entry moved to a different package option. Keep
// leaves the recorded amount as it was; Override replaces it with an amount
// staff typed, which the owning record carries in minor units beside it.
type PricePolicy string

const (
	PricePolicyKeep     PricePolicy = "keep"
	PricePolicyOverride PricePolicy = "override"
)

// IsValid reports whether p is a known PricePolicy.
func (p PricePolicy) IsValid() bool {
	switch p {
	case PricePolicyKeep, PricePolicyOverride:
		return true
	}
	return false
}

// String returns the wire value for p.
func (p PricePolicy) String() string { return string(p) }
