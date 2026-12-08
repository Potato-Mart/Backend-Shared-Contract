package order_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	sales "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/quote"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/quote/quote_enums"
)

func TestOrderJSONCarriesDiscountAdjustmentsInAppliedOrder(t *testing.T) {
	legacyAmount := money.Money{AmountMinor: 500, Currency: "AUD"}
	addBack := money.Money{AmountMinor: -200, Currency: "AUD"}
	order := sales.Order{OrderNumber: "SO-1", DiscountAdjustments: []quote.OrderDiscountAdjustment{
		{
			ID: "amendment_1", Mode: quote_enums.ManualDiscountModeAmount, RequestedAmount: &legacyAmount,
			BaseTotal:     money.Money{AmountMinor: 4500, Currency: "AUD"},
			AppliedAmount: legacyAmount, AppliedTax: money.Money{AmountMinor: 45, Currency: "AUD"},
			AppliedAt: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), Legacy: true,
		},
		{
			ID: "amendment_2", Mode: quote_enums.ManualDiscountModeAmount, RequestedAmount: &addBack,
			BaseTotal:     money.Money{AmountMinor: 4000, Currency: "AUD"},
			AppliedAmount: addBack, AppliedTax: money.Money{AmountMinor: -18, Currency: "AUD"},
			Reason: "Customer kept the replacement", ActorUserID: "staff_1",
			AppliedAt: time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC),
		},
	}}
	payload, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	want := `"discount_adjustments":[{"id":"amendment_1","mode":"amount","requested_amount":{"amount_minor":500,"currency":"AUD"},"base_total":{"amount_minor":4500,"currency":"AUD"},"applied_amount":{"amount_minor":500,"currency":"AUD"},"applied_tax":{"amount_minor":45,"currency":"AUD"},"applied_at":"2026-11-20T00:00:00Z","legacy":true},{"id":"amendment_2","mode":"amount","requested_amount":{"amount_minor":-200,"currency":"AUD"},"base_total":{"amount_minor":4000,"currency":"AUD"},"applied_amount":{"amount_minor":-200,"currency":"AUD"},"applied_tax":{"amount_minor":-18,"currency":"AUD"},"reason":"Customer kept the replacement","actor_user_id":"staff_1","applied_at":"2026-12-08T01:02:03Z"}],"shipping_amount"`
	if !strings.Contains(string(payload), want) {
		t.Fatalf("order JSON = %s, want %s", payload, want)
	}
	var decoded sales.Order
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.DiscountAdjustments, order.DiscountAdjustments) {
		t.Fatalf("discount adjustments decoded to %+v, want %+v", decoded.DiscountAdjustments, order.DiscountAdjustments)
	}
}

func TestOrderJSONOmitsAbsentDiscountAdjustments(t *testing.T) {
	for _, order := range []sales.Order{{OrderNumber: "SO-1"}, {OrderNumber: "SO-1", DiscountAdjustments: []quote.OrderDiscountAdjustment{}}} {
		raw, err := json.Marshal(order)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), `"discount_adjustments"`) {
			t.Fatalf("empty discount adjustments must be omitted: %s", raw)
		}
	}
}
