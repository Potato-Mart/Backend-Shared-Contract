package campaign

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/marketing/campaign/campaign_enums"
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
}
