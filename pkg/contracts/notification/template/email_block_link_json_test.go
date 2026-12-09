package template

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link/link_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/push"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
)

// Wire shape only: Notification owns marker parsing, colour and count rules.
func TestEmailBlockTargetsLinksAndProductsRoundTrip(t *testing.T) {
	raw := []byte(`[` +
		`{"id":"copy","kind":"paragraph","text":"Hi {{customer.given_name|\"there\"}}, see [our deals]{1} and [the brand]{2}.","links":[{"id":1,"target":{"kind":"campaign","ref":"summer"}},{"id":2,"target":{"kind":"brand","ref":"potato-farm"}}]},` +
		`{"id":"cta","kind":"button","text":"Shop now","target":{"kind":"page","page_code":"home"},"style":{"alignment":"center","background_color":"#1A2B3C","text_color":"#FFFFFF"}},` +
		`{"id":"hero","kind":"image","target":{"kind":"web","url":"https://example.com/sale"},"media":{"code":"hero"},"alt_text":"Sale"},` +
		`{"id":"picks","kind":"products","products":{"source":"skus","sku_codes":["SKU-1","SKU-2"],"columns":2,"show_price":true}},` +
		`{"id":"brand-grid","kind":"products","products":{"source":"brand","brand_slug":"potato-farm","columns":3,"limit":6,"show_price":false}}` +
		`]`)
	var blocks []EmailTemplateBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 5 {
		t.Fatalf("blocks = %d, want 5", len(blocks))
	}
	paragraph, button, image, skus, brand := blocks[0], blocks[1], blocks[2], blocks[3], blocks[4]
	if len(paragraph.Links) != 2 || paragraph.Links[0].ID != 1 || paragraph.Links[0].Target.Kind != link_enums.LinkTargetKindCampaign ||
		paragraph.Links[1].Target.Ref != "potato-farm" || paragraph.Target != nil {
		t.Fatal("paragraph links changed")
	}
	if button.Target == nil || button.Target.PageCode != link_enums.LinkPageCodeHome || button.ActionURL != "" ||
		button.Style == nil || button.Style.BackgroundColor != "#1A2B3C" || button.Style.TextColor != "#FFFFFF" {
		t.Fatal("button target or colours changed")
	}
	if image.Target == nil || image.Target.URL != "https://example.com/sale" || image.Media == nil {
		t.Fatal("image target changed")
	}
	if skus.Kind != template_enums.EmailTemplateBlockKindProducts || skus.Products == nil ||
		skus.Products.Source != template_enums.EmailProductsSourceSKUs || len(skus.Products.SKUCodes) != 2 ||
		skus.Products.Columns != 2 || skus.Products.Limit != 0 || !skus.Products.ShowPrice {
		t.Fatal("sku products block changed")
	}
	if brand.Products == nil || brand.Products.Source != template_enums.EmailProductsSourceBrand ||
		brand.Products.BrandSlug != "potato-farm" || brand.Products.Limit != 6 || brand.Products.ShowPrice {
		t.Fatal("brand products block changed")
	}
	got, err := json.Marshal(blocks)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("round trip = %s, err=%v", got, err)
	}
}

func TestPushTargetIsOptional(t *testing.T) {
	cases := []struct {
		value push.PushNotification
		want  string
	}{
		{push.PushNotification{Title: "Title", Body: "Body"}, `{"title":"Title","body":"Body"}`},
		{
			push.PushNotification{Title: "Title", Body: "Body", Target: &link.LinkTarget{Kind: link_enums.LinkTargetKindSelection, Ref: "weekly-picks"}},
			`{"title":"Title","body":"Body","target":{"kind":"selection","ref":"weekly-picks"}}`,
		},
	}
	for _, tc := range cases {
		got, err := json.Marshal(tc.value)
		if err != nil || string(got) != tc.want {
			t.Errorf("push JSON = %s, err=%v; want %s", got, err, tc.want)
		}
	}
}
