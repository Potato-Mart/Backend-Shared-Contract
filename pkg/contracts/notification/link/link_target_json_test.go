package link_test

import (
	"encoding/json"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link/link_enums"
)

// These cases pin the wire shape only. Notification owns which fields each
// kind requires and which channels accept a kind.
func TestLinkTargetJSONOmitsFieldsAKindDoesNotUse(t *testing.T) {
	cases := []struct {
		name   string
		target link.LinkTarget
		want   string
	}{
		{"product", link.LinkTarget{Kind: link_enums.LinkTargetKindProduct, Ref: "SKU-1001"}, `{"kind":"product","ref":"SKU-1001"}`},
		{"coupon", link.LinkTarget{Kind: link_enums.LinkTargetKindCoupon, Ref: "coupon-1"}, `{"kind":"coupon","ref":"coupon-1"}`},
		{"page", link.LinkTarget{Kind: link_enums.LinkTargetKindPage, PageCode: link_enums.LinkPageCodeGiftCards}, `{"kind":"page","page_code":"gift_cards"}`},
		{"category page", link.LinkTarget{Kind: link_enums.LinkTargetKindPage, PageCode: link_enums.LinkPageCodeCategory, Ref: "snacks"}, `{"kind":"page","ref":"snacks","page_code":"category"}`},
		{"web", link.LinkTarget{Kind: link_enums.LinkTargetKindWeb, URL: "https://example.com/offer"}, `{"kind":"web","url":"https://example.com/offer"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.target)
			if err != nil || string(got) != tc.want {
				t.Fatalf("JSON = %s, err=%v; want %s", got, err, tc.want)
			}
			var decoded link.LinkTarget
			if err := json.Unmarshal(got, &decoded); err != nil || decoded != tc.target {
				t.Fatalf("round trip = %+v, err=%v; want %+v", decoded, err, tc.target)
			}
		})
	}
}
