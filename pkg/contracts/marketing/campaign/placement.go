package campaign

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/marketing/campaign/campaign_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
)

// Placement has independent ordering and artwork for one presentation position.
type Placement struct {
	Position  campaign_enums.CampaignPlacement  `json:"position"`
	Platforms []campaign_enums.CampaignPlatform `json:"platforms"`
	Priority  int                               `json:"priority"`
	Media     *security.ObjectMedia             `json:"media,omitempty"`
	// Enabled is optional. Nil means enabled, so placements written before
	// this field existed stay shown. False keeps the placement's media and
	// priority but hides it from the storefront; it is a pointer so an absent
	// value never decodes as false.
	Enabled *bool `json:"enabled,omitempty"`
	// ClickTarget is optional: where a tap on this placement (a banner, the
	// announcement bar, the home modal) goes. Nil opens the campaign page, as
	// before. The same target serves the web and the apps; place a campaign
	// twice, per platform, when they need different targets. Readers drop a
	// target that has stopped working, like Campaign.CoverTarget.
	ClickTarget *link.LinkTarget `json:"click_target,omitempty"`
}
