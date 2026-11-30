package orders_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order/order_enums"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/orders"
)

func TestOrderEventsCarryOptionalRevisionAndCampaign(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	total := money.Money{AmountMinor: 1_000, Currency: "AUD"}

	created := event.OrderCreatedEvent{OrderID: "o-1", OrderNumber: "SO-1", Total: total, CreatedAt: at, Revision: 1, CampaignID: "camp-1"}
	var decodedCreated event.OrderCreatedEvent
	keys := v5358OrderJSONRoundTrip(t, created, &decodedCreated)
	if keys["revision"] != "1" || keys["campaign_id"] != `"camp-1"` ||
		decodedCreated.Revision != 1 || decodedCreated.CampaignID != "camp-1" {
		t.Fatalf("order created revision/campaign did not round-trip: %+v", keys)
	}

	changed := event.OrderStatusChangedEvent{OrderID: "o-1", OrderNumber: "SO-1", Status: order_enums.SalesOrderStatus("processing"), ChangedAt: at, Revision: 2}
	var decodedChanged event.OrderStatusChangedEvent
	if keys := v5358OrderJSONRoundTrip(t, changed, &decodedChanged); keys["revision"] != "2" || decodedChanged.Revision != 2 {
		t.Fatalf("order status changed revision did not round-trip: %+v", keys)
	}

	cancelled := event.OrderCancelledEvent{OrderID: "o-1", OrderNumber: "SO-1", CancelledAt: at, Revision: 3}
	var decodedCancelled event.OrderCancelledEvent
	if keys := v5358OrderJSONRoundTrip(t, cancelled, &decodedCancelled); keys["revision"] != "3" || decodedCancelled.Revision != 3 {
		t.Fatalf("order cancelled revision did not round-trip: %+v", keys)
	}

	fact := event.OrderFact{FactID: "fact-1", OrderNumber: "SO-1", Status: "paid", Total: total, FactOccurredAt: at, Revision: 4, CampaignID: "camp-1"}
	var decodedFact event.OrderFact
	if keys := v5358OrderJSONRoundTrip(t, fact, &decodedFact); keys["revision"] != "4" || keys["campaign_id"] != `"camp-1"` ||
		decodedFact.Revision != 4 || decodedFact.CampaignID != "camp-1" {
		t.Fatalf("order fact revision/campaign did not round-trip: %+v", keys)
	}

	// Publishers that predate revisions emit neither key.
	for _, legacy := range []any{
		event.OrderCreatedEvent{OrderID: "o-1", OrderNumber: "SO-1", Total: total, CreatedAt: at},
		event.OrderStatusChangedEvent{OrderID: "o-1", OrderNumber: "SO-1", ChangedAt: at},
		event.OrderCancelledEvent{OrderID: "o-1", OrderNumber: "SO-1", CancelledAt: at},
		event.OrderFact{FactID: "fact-1", OrderNumber: "SO-1", Status: "paid", Total: total, FactOccurredAt: at},
	} {
		payload, err := json.Marshal(legacy)
		if err != nil {
			t.Fatalf("marshal %T: %v", legacy, err)
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(payload, &object); err != nil {
			t.Fatalf("unmarshal %T: %v", legacy, err)
		}
		for _, key := range []string{"revision", "campaign_id"} {
			if _, ok := object[key]; ok {
				t.Fatalf("%T emits empty %s: %s", legacy, key, payload)
			}
		}
	}
}

func TestOrderCreatedEventAndFactCarryOptionalSubdivisionCode(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	total := money.Money{AmountMinor: 1_000, Currency: "AUD"}

	var decodedCreated event.OrderCreatedEvent
	if keys := v5358OrderJSONRoundTrip(t, event.OrderCreatedEvent{OrderID: "o-1", OrderNumber: "SO-1", Total: total, CreatedAt: at, SubdivisionCode: "VIC"}, &decodedCreated); keys["subdivision_code"] != `"VIC"` || decodedCreated.SubdivisionCode != "VIC" {
		t.Fatalf("order created subdivision code did not round-trip: %+v", keys)
	}
	var decodedFact event.OrderFact
	if keys := v5358OrderJSONRoundTrip(t, event.OrderFact{FactID: "fact-1", OrderNumber: "SO-1", Status: "paid", Total: total, FactOccurredAt: at, SubdivisionCode: "NSW"}, &decodedFact); keys["subdivision_code"] != `"NSW"` || decodedFact.SubdivisionCode != "NSW" {
		t.Fatalf("order fact subdivision code did not round-trip: %+v", keys)
	}

	for _, legacy := range []any{
		event.OrderCreatedEvent{OrderID: "o-1", OrderNumber: "SO-1", Total: total, CreatedAt: at},
		event.OrderFact{FactID: "fact-1", OrderNumber: "SO-1", Status: "paid", Total: total, FactOccurredAt: at},
	} {
		var target map[string]json.RawMessage
		if keys := v5358OrderJSONRoundTrip(t, legacy, &target); keys["subdivision_code"] != "" {
			t.Fatalf("%T emits empty subdivision_code: %+v", legacy, keys)
		}
	}
}

// v5358OrderJSONRoundTrip marshals value, decodes it into target and returns
// the raw wire value of each key.
func v5358OrderJSONRoundTrip(t *testing.T, value, target any) map[string]string {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	if err := json.Unmarshal(payload, target); err != nil {
		t.Fatalf("unmarshal %T: %v", value, err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatalf("unmarshal %T object: %v", value, err)
	}
	keys := make(map[string]string, len(object))
	for key, raw := range object {
		keys[key] = string(raw)
	}
	return keys
}
