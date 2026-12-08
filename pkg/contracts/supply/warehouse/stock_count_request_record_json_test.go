package warehouse_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse/warehouse_enums"
)

func assertWarehouseJSON(t *testing.T, value any, want string) []byte {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	var gotShape, wantShape any
	if err := json.Unmarshal(payload, &gotShape); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantShape); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(gotShape, wantShape) {
		t.Fatalf("%T JSON = %s, want %s", value, payload, want)
	}
	return payload
}

func TestStockCountRequestPendingOmitsDecisionFields(t *testing.T) {
	requested := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	request := warehouse.StockCountRequestRecord{
		ID: "scr_1", Number: "CR-000001", DepotCode: "A7", LocationCode: "A-01-01", Mode: "EACH",
		Status: warehouse_enums.StockCountRequestStatusPending, ReasonCode: "COUNT_CORRECTION",
		RequestedBy: "user_1", RequestedAt: requested, SnapshotToken: "snap_1",
		Lines: []warehouse.StockCountRequestLine{{
			SKUCode: "A00001", PackageCode: "A00001-EA", ExpectedBaseUnits: 5, CountedBaseUnits: 3,
			Result: warehouse_enums.StockCountRequestLineOutcomePending,
		}},
		Revision: 1, CreatedAt: requested, UpdatedAt: requested,
	}
	assertWarehouseJSON(t, request, `{
		"id":"scr_1","number":"CR-000001","depot_code":"A7","location_code":"A-01-01","mode":"EACH",
		"status":"PENDING","reason_code":"COUNT_CORRECTION","requested_by":"user_1",
		"requested_at":"2026-12-08T01:02:03Z","snapshot_token":"snap_1",
		"lines":[{"sku_code":"A00001","package_code":"A00001-EA","expected_base_units":5,"counted_base_units":3,"result":"PENDING"}],
		"revision":1,"created_at":"2026-12-08T01:02:03Z","updated_at":"2026-12-08T01:02:03Z"
	}`)
}

func TestStockCountRequestDecidedRoundTrip(t *testing.T) {
	at := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	decided := at.Add(time.Hour)
	applied := int64(-2)
	request := warehouse.StockCountRequestRecord{
		ID: "scr_1", Number: "CR-000001", DepotCode: "A7", LocationCode: "C-01-01", MarketCode: "AU-VIC", Mode: "CASE",
		Status: warehouse_enums.StockCountRequestStatusApproved, ReasonCode: "MISSING", Note: "top shelf",
		RequestedBy: "user_1", RequestedAt: at, DecidedBy: "user_2", DecidedAt: &decided, DecisionReason: "checked",
		SnapshotToken: "snap_1",
		Lines: []warehouse.StockCountRequestLine{
			{
				SKUCode: "A00001", PackageCode: "A00001-CS", LotID: "lot_1",
				DateMark:          &warehouse.InventoryDateMark{Kind: warehouse_enums.InventoryDateMarkBestBefore, DateMarkAt: at, Timezone: "Australia/Melbourne"},
				ExpectedBaseUnits: 24, CountedBaseUnits: 22,
				Result: warehouse_enums.StockCountRequestLineOutcomeApplied, AppliedBaseUnits: &applied,
			},
			{
				SKUCode: "A00002", PackageCode: "A00002-CS", ExpectedBaseUnits: 0, CountedBaseUnits: 12,
				Result: warehouse_enums.StockCountRequestLineOutcomeRefused, RefusalReason: "no_cost",
			},
		},
		Revision: 2, CreatedAt: at, UpdatedAt: decided,
	}
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var decoded warehouse.StockCountRequestRecord
	if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(decoded, request) {
		t.Fatalf("round trip = %+v, %v", decoded, err)
	}
	var shape map[string]any
	if err := json.Unmarshal(payload, &shape); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"market_code", "note", "decided_by", "decided_at", "decision_reason"} {
		if _, ok := shape[key]; !ok {
			t.Fatalf("decided request lacks %s: %s", key, payload)
		}
	}
	lines := shape["lines"].([]any)
	if lines[0].(map[string]any)["applied_base_units"] != float64(-2) {
		t.Fatalf("applied_base_units = %v", lines[0])
	}
	if lines[1].(map[string]any)["refusal_reason"] != "no_cost" {
		t.Fatalf("refusal_reason = %v", lines[1])
	}
}

func TestStockCountRecordJSON(t *testing.T) {
	at := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	assertWarehouseJSON(t, warehouse.StockCountRecord{
		ID: "rec_1", DepotCode: "A7", LocationCode: "A-01-01", SKUCode: "A00001", PackageCode: "A00001-EA",
		CountedAt: at, CountedBy: "user_1", Matched: true, ExpectedBaseUnits: 4, CountedBaseUnits: 4,
		Source: warehouse_enums.StockCountRecordSourceLocationCount, CountID: "count_1",
	}, `{
		"id":"rec_1","depot_code":"A7","location_code":"A-01-01","sku_code":"A00001","package_code":"A00001-EA",
		"counted_at":"2026-12-08T01:02:03Z","counted_by":"user_1","matched":true,
		"expected_base_units":4,"counted_base_units":4,"source":"location_count","count_id":"count_1"
	}`)
	assertWarehouseJSON(t, warehouse.StockCountRecord{
		ID: "rec_2", DepotCode: "A7", LocationCode: "A-01-01", SKUCode: "A00001", PackageCode: "A00001-EA",
		CountedAt: at, CountedBy: "user_1", Matched: false, ExpectedBaseUnits: 4, CountedBaseUnits: 0,
		Source: warehouse_enums.StockCountRecordSourceCountRequest, RequestID: "scr_1",
	}, `{
		"id":"rec_2","depot_code":"A7","location_code":"A-01-01","sku_code":"A00001","package_code":"A00001-EA",
		"counted_at":"2026-12-08T01:02:03Z","counted_by":"user_1","matched":false,
		"expected_base_units":4,"counted_base_units":0,"source":"count_request","request_id":"scr_1"
	}`)
}
