package template

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link/link_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
)

// Wire shape only: Notification owns the colour, size, marker and label rules.
func TestEmailTextStylesAndHeaderBarRoundTrip(t *testing.T) {
	raw := []byte(`[` +
		`{"id":"top","kind":"header_bar","style":{"alignment":"center","text":{"font_size":14},"section_color":"#F4EFE6"},"header":{"items":[{"id":"brand","kind":"text","label":"Potato Mart"},{"id":"shop","kind":"link","label":"Shop","target":{"kind":"page","page_code":"home"},"style":{"underline":false}},{"id":"deals","kind":"button","label":"Deals","target":{"kind":"campaign","ref":"summer"},"background_color":"#17603A","new_line":true}],"gap":0}},` +
		`{"id":"title","kind":"heading","text":"Big [sale]{1}","level":1,"style":{"text":{"font_family":"georgia","font_size":32,"weight":"thin","italic":true,"underline":false,"color":"#112233","highlight":"#FFEE00"}},"text_marks":[{"id":1,"style":{"weight":"bold","italic":false}}]},` +
		`{"id":"copy","kind":"paragraph","text":"See [our]{1}[ deals]{2}.","links":[{"id":1,"target":{"kind":"campaign","ref":"summer"}},{"id":2,"target":{"kind":"campaign","ref":"summer"}}],"text_marks":[{"id":2,"style":{"weight":"bold"}}]},` +
		`{"id":"picks","kind":"products","products":{"source":"skus","sku_codes":["SKU-1"],"columns":2,"show_price":true,"styles":{"brand":{"color":"#445566"},"name":{"weight":"regular"},"price":{"font_size":18},"link":{"color":"#AA0000"}}}}` +
		`]`)
	var blocks []EmailTemplateBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 4 {
		t.Fatalf("blocks = %d, want 4", len(blocks))
	}
	header, heading, copy, picks := blocks[0], blocks[1], blocks[2], blocks[3]
	if header.Kind != template_enums.EmailTemplateBlockKindHeaderBar || header.Header == nil || len(header.Header.Items) != 3 ||
		header.Header.Gap == nil || *header.Header.Gap != 0 || header.Style == nil || header.Style.SectionColor != "#F4EFE6" ||
		header.Style.Text == nil || header.Style.Text.FontSize != 14 {
		t.Fatal("header bar block changed")
	}
	if items := header.Header.Items; items[0].Kind != template_enums.EmailHeaderItemKindText || items[0].Target != nil ||
		items[1].Kind != template_enums.EmailHeaderItemKindLink || items[1].Target == nil || items[1].Target.PageCode != link_enums.LinkPageCodeHome ||
		items[1].Style == nil || items[1].Style.Underline == nil || *items[1].Style.Underline ||
		items[2].Kind != template_enums.EmailHeaderItemKindButton || items[2].BackgroundColor != "#17603A" ||
		items[0].NewLine || items[1].NewLine || !items[2].NewLine {
		t.Fatal("header bar items changed")
	}
	if style := heading.Style.Text; style == nil || style.FontFamily != template_enums.EmailTextFontGeorgia || style.FontSize != 32 ||
		style.Weight != template_enums.EmailTextWeightThin || style.Italic == nil || !*style.Italic || style.Underline == nil || *style.Underline ||
		style.Color != "#112233" || style.Highlight != "#FFEE00" {
		t.Fatal("block text style changed")
	}
	if marks := heading.TextMarks; len(marks) != 1 || marks[0].ID != 1 || marks[0].Style.Weight != template_enums.EmailTextWeightBold ||
		marks[0].Style.Italic == nil || *marks[0].Style.Italic {
		t.Fatal("text marks changed")
	}
	if len(copy.Links) != 2 || len(copy.TextMarks) != 1 || copy.TextMarks[0].ID != copy.Links[1].ID {
		t.Fatal("a marker must be able to carry both a link and a style")
	}
	if styles := picks.Products.Styles; styles == nil || styles.Brand == nil || styles.Name == nil || styles.Price == nil || styles.Link == nil ||
		styles.Link.Color != "#AA0000" {
		t.Fatal("product styles changed")
	}
	got, err := json.Marshal(blocks)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("round trip = %s, err=%v", got, err)
	}
}

// Documents written before v53.77.0 keep their exact bytes: every field this
// version adds is left out when it is not used.
func TestEmailTextStyleFieldsAreOptional(t *testing.T) {
	raw := `{"id":"cta","kind":"button","text":"Shop now","target":{"kind":"page","page_code":"home"},"style":{"alignment":"center","background_color":"#1A2B3C","text_color":"#FFFFFF"}}`
	var block EmailTemplateBlock
	if err := json.Unmarshal([]byte(raw), &block); err != nil {
		t.Fatal(err)
	}
	if block.TextMarks != nil || block.Header != nil || block.Style.Text != nil || block.Style.SectionColor != "" {
		t.Fatal("absent styles must stay absent")
	}
	got, err := json.Marshal(block)
	if err != nil || string(got) != raw {
		t.Fatalf("block JSON = %s, err=%v", got, err)
	}
	for _, tc := range []struct {
		value any
		want  string
	}{
		{EmailTextStyle{}, `{}`},
		{EmailProductsStyles{}, `{}`},
		{EmailHeaderBar{Items: []EmailHeaderItem{}}, `{"items":[]}`},
		{EmailHeaderItem{ID: "shop", Kind: template_enums.EmailHeaderItemKindLink}, `{"id":"shop","kind":"link","label":""}`},
		{EmailTextMark{ID: 60}, `{"id":60,"style":{}}`},
	} {
		got, err := json.Marshal(tc.value)
		if err != nil || string(got) != tc.want {
			t.Errorf("%T JSON = %s, err=%v; want %s", tc.value, got, err, tc.want)
		}
	}
}
