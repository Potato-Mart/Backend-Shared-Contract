package order_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	sales "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"
)

// TestShippingDiscountIsAnAdditiveOrderField pins v53.85.0: a delivery
// coupon waives part of the gross ShippingAmount on the order itself, carried
// as shipping_discount_amount with the waiving coupon code, and orders that
// predate it decode with a zero waiver and no code.
func TestShippingDiscountIsAnAdditiveOrderField(t *testing.T) {
	order := sales.Order{
		ShippingAmount:             money.Money{AmountMinor: 995, Currency: "AUD"},
		ShippingDiscountAmount:     money.Money{AmountMinor: 995, Currency: "AUD"},
		ShippingDiscountCouponCode: "FREEDEL",
		Total:                      money.Money{AmountMinor: 4200, Currency: "AUD"},
	}
	raw, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"shipping_amount":{"amount_minor":995,"currency":"AUD"}`,
		`"shipping_discount_amount":{"amount_minor":995,"currency":"AUD"}`,
		`"shipping_discount_coupon_code":"FREEDEL"`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("order wire shape %s lacks %s", raw, want)
		}
	}
	var decoded sales.Order
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ShippingDiscountAmount != order.ShippingDiscountAmount ||
		decoded.ShippingDiscountCouponCode != "FREEDEL" {
		t.Fatalf("shipping discount round trip = %+v / %q",
			decoded.ShippingDiscountAmount, decoded.ShippingDiscountCouponCode)
	}

	raw, err = json.Marshal(sales.Order{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "shipping_discount_coupon_code") {
		t.Fatalf("order without a waiver must omit shipping_discount_coupon_code: %s", raw)
	}

	var legacy sales.Order
	legacyJSON := `{"id":"o-1","shipping_amount":{"amount_minor":995,"currency":"AUD"},"coupon_code":"FREEDEL","total":{"amount_minor":5195,"currency":"AUD"}}`
	if err := json.Unmarshal([]byte(legacyJSON), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.ShippingDiscountAmount != (money.Money{}) || legacy.ShippingDiscountCouponCode != "" {
		t.Fatalf("legacy order must decode with no shipping waiver: %+v / %q",
			legacy.ShippingDiscountAmount, legacy.ShippingDiscountCouponCode)
	}
}
