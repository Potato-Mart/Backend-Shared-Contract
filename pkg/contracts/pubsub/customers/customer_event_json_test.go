package customers_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers"
)

func TestCustomerStatusChangedEventRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.CustomerStatusChangedEvent{
		CustomerNumber: "RC-1",
		PreviousStatus: "ACTIVE",
		Status:         "BLOCKED",
		MarketCode:     "AU-VIC",
		CountryCode:    geography.CountryCode("AU"),
		Revision:       5,
		ChangedAt:      changedAt,
		ChangedBy:      "admin-1",
		RequestID:      "req-1",
	}, "customer_number", "previous_status", "status", "market_code", "country_code", "revision", "changed_at", "changed_by", "request_id")

	assertV5358RoundTrip(t, event.CustomerStatusChangedEvent{
		CustomerNumber: "RC-1", Status: "ACTIVE", Revision: 1, ChangedAt: changedAt,
	}, "customer_number", "status", "revision", "changed_at")
}

func TestWholesaleLifecycleEventsRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	approvedAt := changedAt.Add(-time.Hour)
	assertV5358RoundTrip(t, event.WholesaleApplicationChangedEvent{
		ApplicationID:    "app-1",
		OrganisationCode: "ORG-1",
		PreviousStatus:   "SUBMITTED",
		Status:           "APPROVED",
		MarketCode:       "AU-VIC",
		CountryCode:      geography.CountryCode("AU"),
		Revision:         2,
		ChangedAt:        changedAt,
		ChangedBy:        "admin-1",
	}, "application_id", "organisation_code", "previous_status", "status", "market_code", "country_code", "revision", "changed_at", "changed_by")
	assertV5358RoundTrip(t, event.WholesaleApplicationChangedEvent{
		ApplicationID: "app-1", Status: "SUBMITTED", Revision: 1, ChangedAt: changedAt,
	}, "application_id", "status", "revision", "changed_at")

	assertV5358RoundTrip(t, event.WholesaleOrganisationChangedEvent{
		OrganisationCode: "ORG-1",
		PreviousStatus:   "PENDING",
		Status:           "APPROVED",
		Category:         "RESTAURANT",
		TaxRegistered:    true,
		MarketCode:       "AU-VIC",
		CountryCode:      geography.CountryCode("AU"),
		Revision:         3,
		CreatedAt:        changedAt.Add(-48 * time.Hour),
		ApprovedAt:       &approvedAt,
		ChangedAt:        changedAt,
	}, "organisation_code", "previous_status", "status", "category", "tax_registered", "market_code", "country_code", "revision", "created_at", "approved_at", "changed_at")
	// tax_registered is always present: false is a statement, not missing.
	assertV5358RoundTrip(t, event.WholesaleOrganisationChangedEvent{
		OrganisationCode: "ORG-1", Status: "PENDING", Revision: 1, CreatedAt: changedAt, ChangedAt: changedAt,
	}, "organisation_code", "status", "tax_registered", "revision", "created_at", "changed_at")
}

func TestCustomerEventsCarryOptionalStatusMarketAndRevision(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.CustomerRegisteredEvent{
		CustomerID: "c-1", CustomerNumber: "RC-1", RegisteredAt: at,
		Status: "ACTIVE", MarketCode: "AU-VIC", CountryCode: geography.CountryCode("AU"), Revision: 1,
	}, "customer_id", "customer_number", "registered_at", "status", "market_code", "country_code", "revision")
	assertV5358RoundTrip(t, event.CustomerRegisteredEvent{
		CustomerID: "c-1", CustomerNumber: "RC-1", RegisteredAt: at,
	}, "customer_id", "customer_number", "registered_at")

	assertV5358RoundTrip(t, event.CustomerProfileUpdatedEvent{
		CustomerNumber: "RC-1", UpdatedAt: at,
		Status: "INACTIVE", MarketCode: "AU-NSW", CountryCode: geography.CountryCode("AU"), Revision: 9,
	}, "customer_number", "updated_at", "status", "market_code", "country_code", "revision")
	assertV5358RoundTrip(t, event.CustomerProfileUpdatedEvent{
		CustomerNumber: "RC-1", UpdatedAt: at,
	}, "customer_number", "updated_at")
}

func TestCustomerEventsCarryOptionalBirthMonth(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.CustomerRegisteredEvent{
		CustomerID: "c-1", CustomerNumber: "RC-1", RegisteredAt: at, BirthMonth: 7,
	}, "customer_id", "customer_number", "registered_at", "birth_month")
	assertV5358RoundTrip(t, event.CustomerProfileUpdatedEvent{
		CustomerNumber: "RC-1", UpdatedAt: at, BirthMonth: 12,
	}, "customer_number", "updated_at", "birth_month")
	assertV5358RoundTrip(t, event.CustomerStatusChangedEvent{
		CustomerNumber: "RC-1", Status: "ACTIVE", Revision: 2, ChangedAt: at, BirthMonth: 1,
	}, "customer_number", "status", "revision", "changed_at", "birth_month")

	// An unknown birth month (zero) is omitted, never sent as 0.
	assertV5358RoundTrip(t, event.CustomerStatusChangedEvent{
		CustomerNumber: "RC-1", Status: "ACTIVE", Revision: 2, ChangedAt: at,
	}, "customer_number", "status", "revision", "changed_at")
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

func TestCustomerMergedEventRoundTrip(t *testing.T) {
	occurredAt := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.CustomerMergedEvent{
		MergeOperationID:     "merge-1",
		SourceCustomerNumber: "RC-1",
		TargetCustomerNumber: "RC-2",
		OccurredAt:           occurredAt,
	}, "merge_operation_id", "source_customer_number", "target_customer_number", "occurred_at")
}
