package notification_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/notification"
)

func TestPersonalisationConsentChangedEventRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.PersonalisationConsentChangedEvent{
		CustomerNumber: "RC-1",
		Granted:        true,
		PolicyVersion:  "2026-11",
		Source:         "preference_centre",
		Revision:       4,
		ChangedAt:      changedAt,
	}, "customer_number", "granted", "policy_version", "source", "revision", "changed_at")

	// A withdrawal keeps granted on the wire as an explicit false.
	assertV5358RoundTrip(t, event.PersonalisationConsentChangedEvent{
		CustomerNumber: "RC-1", Revision: 5, ChangedAt: changedAt,
	}, "customer_number", "granted", "revision", "changed_at")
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
