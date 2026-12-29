package orders_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping/shipping_enums"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/orders"
)

// legacyOrderFactWire is a v53.94.0 paid fact, byte for byte.
const legacyOrderFactWire = `{"fact_id":"order_paid:SO-1","order_number":"SO-1","status":"paid","channel":"online","item_count":2,` +
	`"total":{"amount_minor":1210,"currency":"AUD"},"market_code":"AU-VIC","country_code":"AU","depot_code":"MEL",` +
	`"fact_occurred_at":"2026-12-29T01:02:03Z","revision":4,"campaign_id":"camp-1","subdivision_code":"AU-VIC",` +
	`"shipping_amount":{"amount_minor":110,"currency":"AUD"}}`

func strictOrderFact(t *testing.T, wire string) event.OrderFact {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader([]byte(wire)))
	decoder.DisallowUnknownFields()
	var fact event.OrderFact
	if err := decoder.Decode(&fact); err != nil {
		t.Fatalf("strict decode: %v", err)
	}
	return fact
}

// A stored fact is hashed as encoded, so one without the v53.95 report fields
// must keep exactly the bytes v53.94.0 gave it.
func TestOrderFactWithoutReportFieldsKeepsItsEncoding(t *testing.T) {
	fact := strictOrderFact(t, legacyOrderFactWire)
	if fact.DeliveryCategory != "" || fact.DeliverySubdivisionCode != "" || fact.PlacedAt != nil || fact.MerchandiseDiscountNet != nil || fact.GiftCardCount != nil {
		t.Fatalf("absent report fields did not stay unknown: %+v", fact)
	}
	payload, err := json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(payload) != legacyOrderFactWire {
		t.Fatalf("legacy fact encoding changed:\n got %s\nwant %s", payload, legacyOrderFactWire)
	}
}

func TestOrderFactAppendsReportFields(t *testing.T) {
	placedAt := time.Date(2026, 12, 28, 23, 30, 0, 0, time.UTC)
	cards, none := int64(2), int64(0)
	fact := strictOrderFact(t, legacyOrderFactWire)
	fact.DeliveryCategory = shipping_enums.DeliveryCategoryOutsourced
	fact.DeliverySubdivisionCode = "AU-NSW"
	fact.PlacedAt = &placedAt
	fact.MerchandiseDiscountNet = &money.Money{AmountMinor: 250, Currency: "AUD"}
	fact.GiftCardCount = &cards

	want := strings.TrimSuffix(legacyOrderFactWire, "}") + `,"delivery_category":"outsourced","delivery_subdivision_code":"AU-NSW",` +
		`"placed_at":"2026-12-28T23:30:00Z","merchandise_discount_net":{"amount_minor":250,"currency":"AUD"},"gift_card_count":2}`
	payload, err := json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(payload) != want {
		t.Fatalf("fact encoding:\n got %s\nwant %s", payload, want)
	}
	if decoded := strictOrderFact(t, want); !reflect.DeepEqual(decoded, fact) {
		t.Fatalf("round trip = %+v, want %+v", decoded, fact)
	}

	// Zero is a stated value, unlike an absent field.
	fact.MerchandiseDiscountNet, fact.GiftCardCount = &money.Money{Currency: "AUD"}, &none
	payload, err = json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal zero values: %v", err)
	}
	if !strings.HasSuffix(string(payload), `"merchandise_discount_net":{"amount_minor":0,"currency":"AUD"},"gift_card_count":0}`) {
		t.Fatalf("explicit zero values were dropped: %s", payload)
	}
}
