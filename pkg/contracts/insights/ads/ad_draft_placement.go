package ads

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/ads/ads_enums"

// AdDraftPlacement says where a draft ad will live on the platform.
//
// When Mode is existing, AdSetID names an ad set that is already there and the
// settings below are absent. When Mode is new, Campaign and AdSet carry the
// settings for the campaign and ad set to create, in the same normalised shape
// a delivery change uses, and AdSetID is empty. CampaignID may name an
// existing campaign that a new ad set is added to: Campaign and CampaignName
// are then absent, because the campaign and its settings already exist, and
// only the ad set is created.
//
// A Google Performance Max campaign holds asset groups rather than ad groups:
// one asset group per copy language is created from the draft's copy and
// creative, and AdSet is empty.
//
// A new placement also needs the settings that exist only at creation and are
// not delivery settings, so they are not part of AdChangeSet: the names, the
// Meta objective, optimisation goal, billing event and promoted app, and the
// Google campaign type. The sales promoted object — the storefront dataset and
// its purchase event — is not carried here: there is one dataset and the
// owning service supplies it from its own configuration. They are absent on an existing placement. Which of
// them a platform requires, and which pairings are allowed, is decided by the
// owning service.
type AdDraftPlacement struct {
	Mode             ads_enums.AdPlacementMode     `json:"mode,omitempty"`
	CampaignID       string                        `json:"campaign_id,omitempty"`
	AdSetID          string                        `json:"ad_set_id,omitempty"`
	Campaign         *AdChangeSet                  `json:"campaign,omitempty"`
	AdSet            *AdChangeSet                  `json:"ad_set,omitempty"`
	CampaignName     string                        `json:"campaign_name,omitempty"`
	AdSetName        string                        `json:"ad_set_name,omitempty"`
	Objective        ads_enums.AdCampaignObjective `json:"objective,omitempty"`
	CampaignType     ads_enums.AdCampaignType      `json:"campaign_type,omitempty"`
	OptimizationGoal ads_enums.AdOptimizationGoal  `json:"optimization_goal,omitempty"`
	BillingEvent     ads_enums.AdBillingEvent      `json:"billing_event,omitempty"`
	PromotedApp      *AdPromotedApp                `json:"promoted_app,omitempty"`
}
