package ads_enums

// AdOptimizationGoal is what a new Meta ad set asks delivery to maximise.
// Which goals are allowed depends on the campaign objective; the owning
// service decides that pairing.
type AdOptimizationGoal string

const (
	// AdOptimizationGoalOffsiteConversions maximises dataset conversions.
	AdOptimizationGoalOffsiteConversions AdOptimizationGoal = "offsite_conversions"
	// AdOptimizationGoalValue maximises the value of dataset conversions.
	AdOptimizationGoalValue AdOptimizationGoal = "value"
	// AdOptimizationGoalLinkClicks maximises clicks to the landing page.
	AdOptimizationGoalLinkClicks AdOptimizationGoal = "link_clicks"
	// AdOptimizationGoalLandingPageViews maximises landing page loads.
	AdOptimizationGoalLandingPageViews AdOptimizationGoal = "landing_page_views"
	// AdOptimizationGoalAppInstalls maximises app installs.
	AdOptimizationGoalAppInstalls AdOptimizationGoal = "app_installs"
)

// IsValid reports whether g is a known AdOptimizationGoal.
func (g AdOptimizationGoal) IsValid() bool {
	switch g {
	case AdOptimizationGoalOffsiteConversions, AdOptimizationGoalValue, AdOptimizationGoalLinkClicks,
		AdOptimizationGoalLandingPageViews, AdOptimizationGoalAppInstalls:
		return true
	}
	return false
}

func (g AdOptimizationGoal) String() string { return string(g) }
