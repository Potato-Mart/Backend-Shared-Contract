package ads_enums

// AdCampaignObjective is what a new Meta campaign is asked to achieve. It is
// set once, when the campaign is created from a draft, and the first phase
// offers the three outcomes below; every other Meta objective is refused
// rather than guessed at.
type AdCampaignObjective string

const (
	// AdCampaignObjectiveOutcomeSales optimises for purchases reported by the
	// storefront's dataset.
	AdCampaignObjectiveOutcomeSales AdCampaignObjective = "outcome_sales"
	// AdCampaignObjectiveOutcomeTraffic optimises for visits to the
	// storefront.
	AdCampaignObjectiveOutcomeTraffic AdCampaignObjective = "outcome_traffic"
	// AdCampaignObjectiveOutcomeAppPromotion optimises for installs of one of
	// the storefront apps.
	AdCampaignObjectiveOutcomeAppPromotion AdCampaignObjective = "outcome_app_promotion"
)

// IsValid reports whether o is a known AdCampaignObjective.
func (o AdCampaignObjective) IsValid() bool {
	switch o {
	case AdCampaignObjectiveOutcomeSales, AdCampaignObjectiveOutcomeTraffic, AdCampaignObjectiveOutcomeAppPromotion:
		return true
	}
	return false
}

func (o AdCampaignObjective) String() string { return string(o) }
