package ads_enums

// AdCampaignType is the kind of new Google Ads campaign a draft creates. A
// display campaign holds ad groups of responsive display ads; a Performance
// Max campaign holds asset groups instead.
type AdCampaignType string

const (
	// AdCampaignTypeDisplay is a Google display campaign.
	AdCampaignTypeDisplay AdCampaignType = "display"
	// AdCampaignTypePerformanceMax is a Google Performance Max campaign.
	AdCampaignTypePerformanceMax AdCampaignType = "performance_max"
)

// IsValid reports whether t is a known AdCampaignType.
func (t AdCampaignType) IsValid() bool {
	switch t {
	case AdCampaignTypeDisplay, AdCampaignTypePerformanceMax:
		return true
	}
	return false
}

func (t AdCampaignType) String() string { return string(t) }
