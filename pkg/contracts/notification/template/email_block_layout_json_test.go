package template

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
)

// Wire shape only: Notification owns the counts, URL rules and rendering of
// social links, image-text blocks and product layouts.
func TestEmailSocialLinksImageTextAndProductLayoutRoundTrip(t *testing.T) {
	raw := []byte(`[` +
		`{"id":"social","kind":"social_links","social_links":[{"platform":"facebook","url":"https://facebook.com/potatomart"},{"platform":"instagram","url":"https://instagram.com/potatomart"}]},` +
		`{"id":"feature","kind":"image_text","text":"Fresh from [the farm]{1}.","target":{"kind":"campaign","ref":"summer"},"links":[{"id":1,"target":{"kind":"brand","ref":"potato-farm"}}],"media":{"code":"farm"},"alt_text":"Farm","heading":"Summer harvest","button_text":"Shop now","image_position":"right"},` +
		`{"id":"plain","kind":"image_text","text":"Body only.","media":{"code":"plain"},"alt_text":""},` +
		`{"id":"rows","kind":"products","products":{"source":"selection","selection_slug":"weekly-picks","columns":0,"limit":3,"show_price":true,"layout":"alternating"}}` +
		`]`)
	var blocks []EmailTemplateBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 4 {
		t.Fatalf("blocks = %d, want 4", len(blocks))
	}
	social, feature, plain, rows := blocks[0], blocks[1], blocks[2], blocks[3]
	if social.Kind != template_enums.EmailTemplateBlockKindSocialLinks || len(social.SocialLinks) != 2 ||
		social.SocialLinks[0].Platform != template_enums.EmailSocialPlatformFacebook ||
		social.SocialLinks[1].URL != "https://instagram.com/potatomart" {
		t.Fatal("social links block changed")
	}
	if feature.Kind != template_enums.EmailTemplateBlockKindImageText || feature.Heading == nil || *feature.Heading != "Summer harvest" ||
		feature.ButtonText == nil || *feature.ButtonText != "Shop now" || feature.Target == nil ||
		feature.ImagePosition != template_enums.EmailImagePositionRight || feature.Media == nil || len(feature.Links) != 1 {
		t.Fatal("image text block changed")
	}
	if plain.Heading != nil || plain.ButtonText != nil || plain.ImagePosition != "" || plain.AltText == nil || *plain.AltText != "" {
		t.Fatal("optional image text fields must stay absent")
	}
	if rows.Products == nil || rows.Products.Layout != template_enums.EmailProductsLayoutAlternating || rows.Products.Columns != 0 {
		t.Fatal("alternating products block changed")
	}
	got, err := json.Marshal(blocks)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("round trip = %s, err=%v", got, err)
	}
}

// A products block without a layout keeps its earlier wire bytes and means grid.
func TestEmailProductsLayoutIsOptional(t *testing.T) {
	got, err := json.Marshal(EmailProductsBlock{Source: template_enums.EmailProductsSourceSKUs, SKUCodes: []string{"SKU-1"}, Columns: 2})
	if err != nil || string(got) != `{"source":"skus","sku_codes":["SKU-1"],"columns":2,"show_price":false}` {
		t.Fatalf("products JSON = %s, err=%v", got, err)
	}
}
