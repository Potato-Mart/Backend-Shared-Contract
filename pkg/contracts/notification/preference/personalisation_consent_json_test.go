package preference_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/preference"
)

func TestPersonalisationConsentRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, preference.PersonalisationConsent{
		Granted: true, PolicyVersion: "2026-11", Source: "storefront", ChangedAt: changedAt,
	}, "granted", "policy_version", "source", "changed_at")
	assertV5358RoundTrip(t, preference.PersonalisationConsent{ChangedAt: changedAt}, "granted", "changed_at")
}

func TestNotificationPreferencesPersonalisationIsOptional(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	withConsent := preference.NotificationPreferences{
		ID: "pref-1", UserID: "user-1", Revision: 3,
		Personalisation: &preference.PersonalisationConsent{Granted: true, PolicyVersion: "2026-11", Source: "storefront", ChangedAt: changedAt},
	}
	payload, err := json.Marshal(withConsent)
	if err != nil {
		t.Fatalf("marshal preferences: %v", err)
	}
	var decoded preference.NotificationPreferences
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal preferences: %v", err)
	}
	if decoded.Personalisation == nil || !reflect.DeepEqual(*decoded.Personalisation, *withConsent.Personalisation) {
		t.Fatalf("personalisation consent did not round-trip: %s", payload)
	}

	legacy, err := json.Marshal(preference.NotificationPreferences{ID: "pref-1", UserID: "user-1", Revision: 3})
	if err != nil {
		t.Fatalf("marshal legacy preferences: %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(legacy, &object); err != nil {
		t.Fatalf("unmarshal legacy preferences: %v", err)
	}
	if _, ok := object["personalisation"]; ok {
		t.Fatalf("absent personalisation consent must be omitted: %s", legacy)
	}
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
