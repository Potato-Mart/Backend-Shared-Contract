package ads_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/ads"
	ae "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/ads/ads_enums"
)

// TestMultiAssetCopyRoundTrips pins the variants a Google Performance Max asset
// group (or a responsive display ad) rotates: further headlines and
// descriptions beside the first, and square logos beside the marketing images.
func TestMultiAssetCopyRoundTrips(t *testing.T) {
	entry := ads.AdCopy{
		Locale:       "en-AU",
		Headline:     "Fresh this week",
		Headlines:    []string{"Hampers from $39", "Order by 20 Dec"},
		LongHeadline: "Festive hampers packed in Melbourne, delivered across Victoria",
		Description:  "Pick a hamper and we pack it the same day.",
		Descriptions: []string{"Free delivery over $99."},
		BusinessName: "Potato Mart",
		CallToAction: ae.AdCallToActionShopNow,
		Reviewed:     true,
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		`"headlines":["Hampers from $39","Order by 20 Dec"]`,
		`"descriptions":["Free delivery over $99."]`,
	} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("copy wire shape %s lacks %s", raw, key)
		}
	}
	var decodedCopy ads.AdCopy
	if err := json.Unmarshal(raw, &decodedCopy); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(entry, decodedCopy) {
		t.Fatalf("round trip changed copy: %+v", decodedCopy)
	}

	creative := ads.AdCreative{
		Source:         ae.AdCreativeSourceMedia,
		MediaCodes:     []string{"MED-landscape", "MED-square"},
		LogoMediaCodes: []string{"MED-logo"},
	}
	raw, err = json.Marshal(creative)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"source":"media","media_codes":["MED-landscape","MED-square"],"logo_media_codes":["MED-logo"]}`; string(raw) != want {
		t.Fatalf("creative wire shape = %s, want %s", raw, want)
	}
	var decodedCreative ads.AdCreative
	if err := json.Unmarshal(raw, &decodedCreative); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(creative, decodedCreative) {
		t.Fatalf("round trip changed creative: %+v", decodedCreative)
	}
}

// TestSingleSlotCopyWireShapeIsUnchanged guards the additive promise: copy and
// a creative written before the variants existed encode exactly as they did.
func TestSingleSlotCopyWireShapeIsUnchanged(t *testing.T) {
	raw, err := json.Marshal(ads.AdCopy{Locale: "zh-TW", PrimaryText: "primary", Headline: "headline"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"locale":"zh-TW","primary_text":"primary","headline":"headline"}`; string(raw) != want {
		t.Fatalf("copy wire shape = %s, want %s", raw, want)
	}
	raw, err = json.Marshal(ads.AdCreative{Source: ae.AdCreativeSourcePagePost, PostID: "1_2"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"source":"page_post","post_id":"1_2"}`; string(raw) != want {
		t.Fatalf("creative wire shape = %s, want %s", raw, want)
	}
}
