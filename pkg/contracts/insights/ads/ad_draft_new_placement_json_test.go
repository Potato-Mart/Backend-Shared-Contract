package ads_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/ads"
	ae "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/ads/ads_enums"
)

// TestNewPlacementRoundTripsCreationSettings pins the creation-only settings a
// new placement carries beside the two normalised change sets.
func TestNewPlacementRoundTripsCreationSettings(t *testing.T) {
	daily := money.Money{AmountMinor: 5000, Currency: "AUD"}
	start := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	automatic := false
	placement := ads.AdDraftPlacement{
		Mode:         ae.AdPlacementModeNew,
		CampaignName: "Festive hamper 2026",
		AdSetName:    "Melbourne 25-54",
		Objective:    ae.AdCampaignObjectiveOutcomeAppPromotion,
		Campaign: &ads.AdChangeSet{
			Budget:  &ads.AdBudget{Level: ae.AdLevelCampaign, Daily: &daily},
			Bidding: &ads.AdBidding{Strategy: ae.AdBidStrategyHighestVolume},
		},
		AdSet: &ads.AdChangeSet{
			Targeting:           &ads.AdTargetingSummary{Locations: []string{"AU"}, AgeMin: 25, AgeMax: 54},
			Schedule:            &ads.AdSchedule{StartAt: &start},
			AutomaticPlacements: &automatic,
			Placements:          []string{"facebook", "instagram"},
		},
		OptimizationGoal: ae.AdOptimizationGoalAppInstalls,
		BillingEvent:     ae.AdBillingEventImpressions,
		PromotedApp: &ads.AdPromotedApp{
			ApplicationID:  "1234567890",
			ObjectStoreURL: "https://apps.apple.com/au/app/id1234567890",
		},
	}
	raw, err := json.Marshal(placement)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		`"mode":"new"`, `"campaign_name":"Festive hamper 2026"`, `"ad_set_name":"Melbourne 25-54"`,
		`"objective":"outcome_app_promotion"`, `"optimization_goal":"app_installs"`,
		`"billing_event":"impressions"`, `"promoted_app":{"application_id":"1234567890","object_store_url":"https://apps.apple.com/au/app/id1234567890"}`,
	} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("new placement wire shape %s lacks %s", raw, key)
		}
	}
	if strings.Contains(string(raw), "campaign_type") {
		t.Errorf("an unset Google campaign type must be omitted: %s", raw)
	}
	var decoded ads.AdDraftPlacement
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(placement, decoded) {
		t.Fatalf("round trip changed placement: %+v", decoded)
	}

	google := ads.AdDraftPlacement{Mode: ae.AdPlacementModeNew, CampaignType: ae.AdCampaignTypeDisplay}
	raw, err = json.Marshal(google)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"mode":"new","campaign_type":"display"}` {
		t.Fatalf("google new placement wire shape = %s", raw)
	}
}

// TestExistingPlacementWireShapeIsUnchanged guards the additive promise: an
// existing placement written before these fields existed encodes and decodes
// exactly as it did.
func TestExistingPlacementWireShapeIsUnchanged(t *testing.T) {
	const legacy = `{"mode":"existing","ad_set_id":"120215"}`
	var placement ads.AdDraftPlacement
	if err := json.Unmarshal([]byte(legacy), &placement); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(placement)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != legacy {
		t.Fatalf("existing placement wire shape = %s, want %s", raw, legacy)
	}
}

// TestDraftListsPlatformObjectsWithOutcome pins the submission's object list.
func TestDraftListsPlatformObjectsWithOutcome(t *testing.T) {
	draft := ads.AdDraft{
		DraftID:  "DRF-1",
		Platform: ae.AdPlatformGoogle,
		PlatformObjects: []ads.AdDraftPlatformObject{
			{Kind: ae.AdPlatformObjectKindBudget, ID: "customers/1/campaignBudgets/2", Outcome: ae.AdPlatformObjectOutcomeDeleted},
			{Kind: ae.AdPlatformObjectKindCampaign, ID: "customers/1/campaigns/3", Outcome: ae.AdPlatformObjectOutcomeLeftPaused},
		},
	}
	raw, err := json.Marshal(draft)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"draft_id":"DRF-1","platform":"google","platform_objects":[` +
		`{"kind":"budget","id":"customers/1/campaignBudgets/2","outcome":"deleted"},` +
		`{"kind":"campaign","id":"customers/1/campaigns/3","outcome":"left_paused"}]}`
	if string(raw) != want {
		t.Fatalf("draft platform objects wire shape = %s, want %s", raw, want)
	}
	var decoded ads.AdDraft
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(draft, decoded) {
		t.Fatalf("round trip changed draft: %+v", decoded)
	}
	empty, err := json.Marshal(ads.AdDraft{DraftID: "DRF-2"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(empty), "platform_objects") {
		t.Fatalf("a draft never submitted must omit platform_objects: %s", empty)
	}
}
