package payments_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/payments"
)

func TestStripeFeeFactRoundTrip(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	fact := event.StripeFeeFact{
		FactID:         "stripe_fee:txn_1",
		PaymentID:      "pay-1",
		OrderNumber:    "SO-1",
		Gross:          audMoney(10_000),
		Fee:            audMoney(205),
		Net:            audMoney(9_795),
		MarketCode:     "AU-VIC",
		CountryCode:    geography.CountryCode("AU"),
		SettledAt:      at.Add(-time.Hour),
		FactOccurredAt: at,
	}
	assertV5358RoundTrip(t, fact, "fact_id", "payment_id", "order_number", "gross", "fee", "net", "market_code", "country_code", "settled_at", "fact_occurred_at")
	if fact.Gross.AmountMinor-fact.Fee.AmountMinor != fact.Net.AmountMinor {
		t.Fatalf("net must equal gross less fee: %+v", fact)
	}
}

func TestRefundRequestFactRoundTrip(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.RefundRequestFact{
		FactID:         "refund_request:rr-1:APPROVED",
		RequestID:      "rr-1",
		OrderNumber:    "SO-1",
		Outcome:        "APPROVED",
		Amount:         audMoney(1_500),
		Source:         "customer",
		MarketCode:     "AU-VIC",
		CountryCode:    geography.CountryCode("AU"),
		FactOccurredAt: at,
	}, "fact_id", "request_id", "order_number", "outcome", "amount", "source", "market_code", "country_code", "fact_occurred_at")
}

func TestPOSSessionFactRoundTrip(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.POSSessionFact{
		FactID:       "pos_session:ses-1:CLOSED",
		SessionID:    "ses-1",
		RegisterCode: "REG-1",
		DepotCode:    "MEL",
		Action:       "CLOSED",
		OpeningFloat: audMoney(20_000),
		TotalsByMethod: []event.POSMethodTotal{
			{Method: "cash", Sales: audMoney(50_000), Refunds: audMoney(1_000), Count: 12},
			{Method: "card", Sales: audMoney(80_000), Refunds: audMoney(0), Count: 20},
		},
		CashMovements:  audMoney(-5_000),
		MarketCode:     "AU-VIC",
		CountryCode:    geography.CountryCode("AU"),
		FactOccurredAt: at,
	}, "fact_id", "session_id", "register_code", "depot_code", "action", "opening_float", "totals_by_method", "cash_movements", "market_code", "country_code", "fact_occurred_at")

	// An opening fact has no method totals yet.
	assertV5358RoundTrip(t, event.POSSessionFact{
		FactID: "pos_session:ses-1:OPENED", SessionID: "ses-1", RegisterCode: "REG-1", Action: "OPENED",
		OpeningFloat: audMoney(20_000), CashMovements: audMoney(0), FactOccurredAt: at,
	}, "fact_id", "session_id", "register_code", "action", "opening_float", "cash_movements", "fact_occurred_at")

	assertV5358RoundTrip(t, event.POSMethodTotal{Method: "cash", Sales: audMoney(100), Refunds: audMoney(0), Count: 1},
		"method", "sales", "refunds", "count")
}

func TestPaymentAndRefundFactsCarryOptionalAnalyticsContext(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.PaymentFact{
		FactID: "fact_payment_1", PaymentID: "pay-1", OrderNumber: "SO-1", Status: "captured",
		Amount: audMoney(1_000), FactOccurredAt: at,
		DepotCode: "MEL", RetailCustomerNumber: "RC-1", POSSessionID: "ses-1", RegisterCode: "REG-1",
	}, "fact_id", "payment_id", "order_number", "status", "amount", "fact_occurred_at", "depot_code", "retail_customer_number", "pos_session_id", "register_code")
	assertV5358RoundTrip(t, event.PaymentFact{
		FactID: "fact_payment_1", PaymentID: "pay-1", OrderNumber: "SO-1", Status: "captured",
		Amount: audMoney(1_000), FactOccurredAt: at,
	}, "fact_id", "payment_id", "order_number", "status", "amount", "fact_occurred_at")

	assertV5358RoundTrip(t, event.RefundFact{
		FactID: "fact_refund_1", RefundID: "refund-1", OrderNumber: "SO-1", Status: "completed",
		Amount: audMoney(1_000), FactOccurredAt: at, RequestID: "rr-1", Method: "card",
	}, "fact_id", "refund_id", "order_number", "status", "amount", "fact_occurred_at", "request_id", "method")
	assertV5358RoundTrip(t, event.RefundFact{
		FactID: "fact_refund_1", RefundID: "refund-1", OrderNumber: "SO-1", Status: "completed",
		Amount: audMoney(1_000), FactOccurredAt: at,
	}, "fact_id", "refund_id", "order_number", "status", "amount", "fact_occurred_at")
}

// assertV5358RoundTrip marshals value, requires exactly wantKeys on the wire
// and requires the payload to decode back to an equal value.
func assertV5358RoundTrip[T any](t *testing.T, value T, wantKeys ...string) {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatalf("unmarshal %T object: %v", value, err)
	}
	if len(object) != len(wantKeys) {
		t.Fatalf("%T JSON has %d keys, want %v: %s", value, len(object), wantKeys, payload)
	}
	for _, key := range wantKeys {
		if _, ok := object[key]; !ok {
			t.Fatalf("%T JSON missing %q: %s", value, key, payload)
		}
	}
	var decoded T
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal %T: %v", value, err)
	}
	if !reflect.DeepEqual(decoded, value) {
		t.Fatalf("%T did not round-trip:\n got %+v\nwant %+v", value, decoded, value)
	}
}
