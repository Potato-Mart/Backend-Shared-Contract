package orders_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	analytics "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/sales"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/orders"
)

// TestOrderFactCarriesOptionalRevenueFields locks the v53.73 revenue members:
// they round-trip when set and are absent when a producer predates them, so
// facts stored before them keep their content hash.
func TestOrderFactCarriesOptionalRevenueFields(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	aud := func(minor int64) *money.Money { return &money.Money{AmountMinor: minor, Currency: "AUD"} }
	fact := event.OrderFact{
		FactID: "order_paid:SO-1", OrderNumber: "SO-1", Status: "paid", Total: *aud(1_210), FactOccurredAt: at,
		ShippingAmount: aud(110),
		Items: []analytics.OrderItemFact{{
			Gross: *aud(1_100), NetAmount: aud(1_000), TaxAmount: aud(100), OrderDiscountNet: aud(50), GiftCard: true,
		}},
	}
	payload, err := json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded event.OrderFact
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.ShippingAmount == nil || decoded.ShippingAmount.AmountMinor != 110 {
		t.Fatalf("shipping_amount did not round-trip: %s", payload)
	}
	item := decoded.Items[0]
	if item.NetAmount == nil || item.NetAmount.AmountMinor != 1_000 || item.TaxAmount == nil || item.TaxAmount.AmountMinor != 100 ||
		item.OrderDiscountNet == nil || item.OrderDiscountNet.AmountMinor != 50 || !item.GiftCard {
		t.Fatalf("item revenue fields did not round-trip: %s", payload)
	}

	legacy := event.OrderFact{
		FactID: "order_paid:SO-1", OrderNumber: "SO-1", Status: "paid", Total: *aud(1_210), FactOccurredAt: at,
		Items: []analytics.OrderItemFact{{Gross: *aud(1_100)}},
	}
	payload, err = json.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatalf("unmarshal legacy: %v", err)
	}
	if _, ok := object["shipping_amount"]; ok {
		t.Fatalf("legacy fact emits shipping_amount: %s", payload)
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(object["items"], &items); err != nil {
		t.Fatalf("unmarshal legacy items: %v", err)
	}
	for _, key := range []string{"net_amount", "tax_amount", "order_discount_net", "gift_card"} {
		if _, ok := items[0][key]; ok {
			t.Fatalf("legacy item emits %s: %s", key, payload)
		}
	}
}
