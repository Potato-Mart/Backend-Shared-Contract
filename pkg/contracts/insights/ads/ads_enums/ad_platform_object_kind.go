package ads_enums

// AdPlatformObjectKind names the kind of platform object a draft submission
// created: a Google campaign budget, a campaign, an ad set (a Google ad group
// or asset group) or an ad.
type AdPlatformObjectKind string

const (
	// AdPlatformObjectKindBudget is a Google campaign budget, which is a
	// resource of its own.
	AdPlatformObjectKindBudget AdPlatformObjectKind = "budget"
	// AdPlatformObjectKindCampaign is a campaign.
	AdPlatformObjectKindCampaign AdPlatformObjectKind = "campaign"
	// AdPlatformObjectKindAdSet is a Meta ad set, a Google ad group or a
	// Google asset group.
	AdPlatformObjectKindAdSet AdPlatformObjectKind = "ad_set"
	// AdPlatformObjectKindAd is an ad.
	AdPlatformObjectKindAd AdPlatformObjectKind = "ad"
)

// IsValid reports whether k is a known AdPlatformObjectKind.
func (k AdPlatformObjectKind) IsValid() bool {
	switch k {
	case AdPlatformObjectKindBudget, AdPlatformObjectKindCampaign, AdPlatformObjectKindAdSet, AdPlatformObjectKindAd:
		return true
	}
	return false
}

func (k AdPlatformObjectKind) String() string { return string(k) }
