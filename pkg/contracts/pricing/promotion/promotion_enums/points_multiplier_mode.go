package promotion_enums

// PointsMultiplierMode is how a points campaign's multiplier combines with the
// member's tier multiplier.
type PointsMultiplierMode string

const (
	// PointsMultiplierModeMultiplyTier multiplies the two: tier 1.5 and campaign
	// 2 earn at 3. It is the default for a campaign that states no mode.
	PointsMultiplierModeMultiplyTier PointsMultiplierMode = "multiply_tier"
	// PointsMultiplierModeCampaignOnly uses the campaign multiplier instead of
	// the tier's, but never earns below the tier: tier 1.5 and campaign 2 earn at
	// 2, tier 3 and campaign 2 earn at 3.
	PointsMultiplierModeCampaignOnly PointsMultiplierMode = "campaign_only"
)

// IsValid reports whether m is a supported points multiplier mode.
func (m PointsMultiplierMode) IsValid() bool {
	switch m {
	case PointsMultiplierModeMultiplyTier, PointsMultiplierModeCampaignOnly:
		return true
	}
	return false
}

// String returns the wire value for m.
func (m PointsMultiplierMode) String() string { return string(m) }
