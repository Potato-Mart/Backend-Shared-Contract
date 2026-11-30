package supply_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/supply"
)

func TestPurchaseOrderChangedEventRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	expectedAt := changedAt.Add(14 * 24 * time.Hour)
	assertV5358RoundTrip(t, event.PurchaseOrderChangedEvent{
		PurchaseOrderNumber: "PO-1",
		SupplierCode:        "SUP-1",
		DepotCode:           "MEL",
		Status:              "ORDERED",
		ExpectedAt:          &expectedAt,
		Lines: []event.PurchaseOrderLine{
			{SKUCode: "A00001", OrderedUnits: 240, ReceivedUnits: 0, CartonSize: 24},
			{SKUCode: "A00002", OrderedUnits: 12, ReceivedUnits: 12},
		},
		Revision:  3,
		ChangedAt: changedAt,
	}, "purchase_order_number", "supplier_code", "depot_code", "status", "expected_at", "lines", "revision", "changed_at")

	assertV5358RoundTrip(t, event.PurchaseOrderChangedEvent{
		PurchaseOrderNumber: "PO-1", SupplierCode: "SUP-1", DepotCode: "MEL", Status: "DRAFT", Revision: 1, ChangedAt: changedAt,
	}, "purchase_order_number", "supplier_code", "depot_code", "status", "revision", "changed_at")

	assertV5358RoundTrip(t, event.PurchaseOrderLine{SKUCode: "A00001", OrderedUnits: 240, ReceivedUnits: 48, CartonSize: 24},
		"sku_code", "ordered_units", "received_units", "units_per_carton")
	assertV5358RoundTrip(t, event.PurchaseOrderLine{SKUCode: "A00001", OrderedUnits: 5},
		"sku_code", "ordered_units", "received_units")
}

func TestSupplierChangedEventRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.SupplierChangedEvent{
		SupplierCode: "SUP-1", Name: "Potato Farms", Status: "ACTIVE", FreightMode: "SEA",
		LeadTimeDays: 42, Revision: 2, ChangedAt: changedAt,
	}, "supplier_code", "name", "status", "freight_mode", "lead_time_days", "revision", "changed_at")
	assertV5358RoundTrip(t, event.SupplierChangedEvent{
		SupplierCode: "SUP-1", Name: "Potato Farms", Status: "ACTIVE", Revision: 1, ChangedAt: changedAt,
	}, "supplier_code", "name", "status", "lead_time_days", "revision", "changed_at")
}

func TestReplenishmentSettingChangedEventRoundTrip(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.ReplenishmentSettingChangedEvent{
		SKUCode: "A00001", DepotCode: "MEL", CartonSize: 24, MinimumOrderQuantity: 48,
		TargetDays: 28, SecondDeliveryDays: 7, Revision: 4, ChangedAt: changedAt,
	}, "sku_code", "depot_code", "units_per_carton", "minimum_order_quantity", "target_days", "second_delivery_days", "revision", "changed_at")
	assertV5358RoundTrip(t, event.ReplenishmentSettingChangedEvent{
		SKUCode: "A00001", DepotCode: "MEL", Revision: 1, ChangedAt: changedAt,
	}, "sku_code", "depot_code", "revision", "changed_at")
}

func TestSearchFactRoundTrip(t *testing.T) {
	at := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.SearchFact{
		FactID:               "search:abc123",
		Query:                "Sweet Potato ",
		NormalisedQuery:      "sweet potato",
		ResultCount:          18,
		ClickedSKU:           "A00001",
		Position:             2,
		Locale:               "en-AU",
		MarketCode:           "AU-VIC",
		Channel:              "web",
		AnonymousIDHash:      "h_9f86d081",
		RetailCustomerNumber: "RC-1",
		FactOccurredAt:       at,
	}, "fact_id", "query", "normalised_query", "result_count", "clicked_sku_code", "position", "locale", "market_code", "channel", "anonymous_id_hash", "retail_customer_number", "fact_occurred_at")

	// A search with no results and no click keeps the result count.
	assertV5358RoundTrip(t, event.SearchFact{
		FactID: "search:def456", Query: "xyz", NormalisedQuery: "xyz", FactOccurredAt: at,
	}, "fact_id", "query", "normalised_query", "result_count", "fact_occurred_at")
}

func TestCatalogProductStatusChangedEventCarriesOptionalStorageAndMarket(t *testing.T) {
	changedAt := time.Date(2026, 11, 30, 1, 2, 3, 0, time.UTC)
	shape := marshalObject(t, event.CatalogProductStatusChangedEvent{
		SKUCode: "A00001", Status: "active", Revision: 2, ChangedAt: changedAt,
		StorageType: "FROZEN", MarketCode: "AU-VIC",
	})
	if shape["storage_type"] != "FROZEN" || shape["market_code"] != "AU-VIC" {
		t.Fatalf("product status changed enrichment did not marshal: %+v", shape)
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
