package pricing_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/pricing"
)

func TestCouponFactRoundTrip(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.CouponFact{
		FactID:               "coupon:cp-1:asg-1:REDEEMED",
		CouponID:             "cp-1",
		CouponCode:           "WELCOME10",
		CouponNames:          []localization.LocalizedName{{Language: "en", Name: "Welcome $10 off"}, {Language: "zh-TW", Name: "迎新折 $10"}},
		AssignmentID:         "asg-1",
		Action:               "REDEEMED",
		RetailCustomerNumber: "RC-1",
		OrderNumber:          "SO-1",
		MarketCode:           "AU-VIC",
		CountryCode:          geography.CountryCode("AU"),
		AcquisitionSource:    "signup",
		FactOccurredAt:       at,
	}, "fact_id", "coupon_id", "coupon_code", "coupon_names", "assignment_id", "action", "retail_customer_number", "order_number", "market_code", "country_code", "acquisition_source", "fact_occurred_at")

	assertV5358RoundTrip(t, event.CouponFact{
		FactID: "coupon:cp-1:ISSUED", CouponID: "cp-1", Action: "ISSUED", FactOccurredAt: at,
	}, "fact_id", "coupon_id", "action", "fact_occurred_at")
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
