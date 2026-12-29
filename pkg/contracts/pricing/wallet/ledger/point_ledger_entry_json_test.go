package ledger_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/promotion/promotion_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/ledger"
)

func TestPointLedgerEntryPointCampaignIsOptional(t *testing.T) {
	const legacy = `{"id":"pl-1","customer_number":"RC-1","delta":100,"reason":"ORDER","related_order_number":"SO-1","balance_after":100,"remaining":100,"created_at":"2026-12-29T00:00:00Z"`
	var entry ledger.PointLedgerEntry
	if err := json.Unmarshal([]byte(legacy+"}"), &entry); err != nil {
		t.Fatalf("decode a row written before the field: %v", err)
	}
	if entry.PointCampaign != nil {
		t.Fatalf("absent campaign decoded as %+v", entry.PointCampaign)
	}
	payload, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !strings.HasPrefix(string(payload), legacy) || strings.Contains(string(payload), "point_campaign") {
		t.Fatalf("row without a campaign changed: %s", payload)
	}

	want := ledger.PointCampaignApplication{
		PromotionID: "promo-1", PromotionRevision: 3,
		Names: []localization.LocalizedName{{Language: "en", Name: "Double points"}, {Language: "zh-TW", Name: "兩倍點數"}},
		Mode:  promotion_enums.PointsMultiplierModeMultiplyTier, TierMultiplier: "1.5", CampaignMultiplier: "2", FinalMultiplier: "3",
	}
	entry.PointCampaign = &want
	payload, err = json.Marshal(entry)
	if err != nil {
		t.Fatalf("encode with a campaign: %v", err)
	}
	const wire = `"point_campaign":{"promotion_id":"promo-1","promotion_revision":3,"names":[{"language":"en","name":"Double points"},{"language":"zh-TW","name":"兩倍點數"}],` +
		`"mode":"multiply_tier","tier_multiplier":"1.5","campaign_multiplier":"2","final_multiplier":"3"}`
	if !strings.Contains(string(payload), wire) {
		t.Fatalf("campaign wire = %s, want %s", payload, wire)
	}
	var decoded ledger.PointLedgerEntry
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode with a campaign: %v", err)
	}
	if decoded.PointCampaign == nil || !reflect.DeepEqual(*decoded.PointCampaign, want) {
		t.Fatalf("campaign round trip = %+v, want %+v", decoded.PointCampaign, want)
	}
}
