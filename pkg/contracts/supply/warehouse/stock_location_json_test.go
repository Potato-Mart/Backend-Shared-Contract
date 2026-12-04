package warehouse_test

import (
	"encoding/json"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/product"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse"

	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging/packaging_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse/warehouse_enums"
)

func TestStockLocationAndBalanceJSONShapes(t *testing.T) {
	location := warehouse.StockLocation{
		ID: "location_1", DepotCode: "AU-VIC-MEL-DC-01",
		LocationCode:    "SYS-ONLINE-STAGE-FROZEN",
		StorageType:     warehouse_enums.LocationStorageFrozen,
		Purpose:         warehouse_enums.StockLocationPurposeOnlineOrderStaging,
		HandlingMode:    warehouse_enums.StockLocationHandlingMixed,
		Access:          warehouse_enums.StockLocationAccessStaffOnly,
		CollectionMode:  warehouse_enums.StockLocationCollectionUnrestricted,
		IsSystemManaged: true, IsActive: true,
	}
	shape := marshalStockLocationObject(t, location)
	for _, key := range []string{"location_code", "storage_type", "purpose", "handling_mode", "access", "collection_mode", "is_system_managed"} {
		if _, ok := shape[key]; !ok {
			t.Fatalf("stock location JSON missing %q: %+v", key, shape)
		}
	}
	for _, key := range []string{"code", "zone"} {
		if _, ok := shape[key]; ok {
			t.Fatalf("stock location JSON retained %q: %+v", key, shape)
		}
	}

	zero := int64(0)
	balanceShape := marshalStockLocationObject(t, warehouse.StockLocationProductBalance{
		AssignmentID: "assignment_1", DepotCode: location.DepotCode,
		LocationCode: location.LocationCode, SKUCode: "A00001",
		PackageComposition: stockLocationComposition(packaging_enums.PackageHandlingUnitEach, "pkg_each", zero, 1),
		OnHandBaseUnits:    zero, ReservedBaseUnits: zero, AvailableBaseUnits: zero,
		IsOutOfStock: true, Revision: 7,
		DepotTimezone: "Australia/Melbourne", AsOf: time.Date(2026, 8, 4, 5, 0, 0, 0, time.UTC),
	})
	for _, key := range []string{"on_hand_base_units", "reserved_base_units", "available_base_units"} {
		if _, ok := balanceShape[key]; !ok {
			t.Fatalf("known zero quantity %q was omitted: %+v", key, balanceShape)
		}
	}
}

func TestStockLocationAssignmentReplacesProductPlacement(t *testing.T) {
	if _, ok := reflect.TypeOf(product.Product{}).FieldByName("PlacingArea"); ok {
		t.Fatal("Product.PlacingArea survived the stock-location assignment cut-over")
	}

	shape := marshalStockLocationObject(t, warehouse.StockLocationAssignment{
		ID:                       "assignment_1",
		DepotCode:                "AU-VIC-MEL-DC-01",
		LocationCode:             "A-01-03",
		SKUCode:                  "A00001",
		ElectronicShelfLabelCode: "ESL-001",
		IsActive:                 true,
	})
	for _, key := range []string{"id", "depot_code", "location_code", "sku_code", "electronic_shelf_label_code", "is_active"} {
		if _, ok := shape[key]; !ok {
			t.Fatalf("stock location assignment JSON missing %q: %+v", key, shape)
		}
	}
}

func stockLocationComposition(unit packaging_enums.PackageHandlingUnit, optionID string, count, unitsPerPackage int64) packaging.PackageCompositionSnapshot {
	baseUnits := count * unitsPerPackage
	return packaging.PackageCompositionSnapshot{
		TotalBaseUnits: baseUnits,
		Components: []packaging.PackageComponentSnapshot{{
			PackageOption:   packaging.PackageOptionRef{SKUCode: "A00001", Code: optionID, Version: 1},
			HandlingUnit:    unit,
			PackageCount:    count,
			UnitsPerPackage: unitsPerPackage,
			BaseUnits:       baseUnits,
		}},
	}
}

func marshalStockLocationObject(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	var shape map[string]any
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatalf("unmarshal %T JSON: %v", value, err)
	}
	return shape
}

func TestStockLocationMixedStorageRoundTrip(t *testing.T) {
	pool := warehouse.StockLocation{
		ID: "location_pool", DepotCode: "A7", LocationCode: "SYS-GOODS-POOL",
		StorageType:     warehouse_enums.LocationStorageMixed,
		Purpose:         warehouse_enums.StockLocationPurposeStandard,
		HandlingMode:    warehouse_enums.StockLocationHandlingMixed,
		Access:          warehouse_enums.StockLocationAccessStaffOnly,
		CollectionMode:  warehouse_enums.StockLocationCollectionUnrestricted,
		IsSystemManaged: true, IsActive: true,
	}
	raw, err := json.Marshal(pool)
	if err != nil {
		t.Fatalf("marshal pool: %v", err)
	}
	var back warehouse.StockLocation
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal pool: %v", err)
	}
	if back.StorageType != warehouse_enums.LocationStorageMixed || !back.StorageType.IsValid() {
		t.Fatalf("storage_type = %q, want MIXED", back.StorageType)
	}
	if got := marshalStockLocationObject(t, pool)["storage_type"]; got != "MIXED" {
		t.Fatalf("storage_type JSON = %v, want MIXED", got)
	}
}

func TestStockLocationCapacityAndCategoryAreOptional(t *testing.T) {
	bare := marshalStockLocationObject(t, warehouse.StockLocation{ID: "location_1"})
	for _, key := range []string{"capacity_cartons", "category"} {
		if _, ok := bare[key]; ok {
			t.Fatalf("empty %s must be omitted: %+v", key, bare)
		}
	}

	capacity := 24
	raw, err := json.Marshal(warehouse.StockLocation{ID: "location_1", CapacityCartons: &capacity, Category: "飲料區"})
	if err != nil {
		t.Fatalf("marshal location: %v", err)
	}
	var back warehouse.StockLocation
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal location: %v", err)
	}
	if back.CapacityCartons == nil || *back.CapacityCartons != 24 || back.Category != "飲料區" {
		t.Fatalf("capacity or category did not round-trip: %s", raw)
	}
}

func TestStockLocationReservePriorityIsOptional(t *testing.T) {
	bare := marshalStockLocationObject(t, warehouse.StockLocation{ID: "location_1"})
	if _, ok := bare["reserve_priority"]; ok {
		t.Fatalf("empty reserve_priority must be omitted: %+v", bare)
	}
	set := marshalStockLocationObject(t, warehouse.StockLocation{ID: "location_1", ReservePriority: warehouse_enums.StockLocationReservePriorityCase})
	if got := set["reserve_priority"]; got != "CASE" {
		t.Fatalf("reserve_priority JSON = %v, want CASE", got)
	}
}

func TestDepotReserveOrderJSONShape(t *testing.T) {
	raw, err := json.Marshal(warehouse.DepotReserveOrder{ShopDepotCode: "A7", Case: []string{"D3", "A7"}, Each: []string{"A7", "D3"}, Revision: 2})
	if err != nil {
		t.Fatalf("marshal reserve order: %v", err)
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatalf("unmarshal object: %v", err)
	}
	for _, key := range []string{"shop_depot_code", "case", "each", "revision"} {
		if _, ok := object[key]; !ok {
			t.Fatalf("missing %s in %s", key, raw)
		}
	}
	empty, _ := json.Marshal(warehouse.DepotReserveOrder{ShopDepotCode: "A7"})
	var emptyObject map[string]any
	_ = json.Unmarshal(empty, &emptyObject)
	for _, key := range []string{"case", "each"} {
		if _, ok := emptyObject[key]; ok {
			t.Fatalf("empty %s must be omitted: %s", key, empty)
		}
	}
	var back warehouse.DepotReserveOrder
	if err := json.Unmarshal(raw, &back); err != nil || len(back.Case) != 2 || back.Case[0] != "D3" || back.Each[0] != "A7" {
		t.Fatalf("reserve order did not round-trip: %s (%v)", raw, err)
	}
}
