package procurement_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	purchase "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/procurement"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/procurement/purchase_enums"
)

func TestPurchaseOrderArchiveFieldsOmittedWhenEmpty(t *testing.T) {
	raw, err := json.Marshal(purchase.PurchaseOrder{ID: "po_1", Status: purchase_enums.PurchaseOrderStatusSubmitted})
	if err != nil {
		t.Fatalf("marshal order: %v", err)
	}
	for _, key := range []string{`"archived_at"`, `"archived_by"`} {
		if strings.Contains(string(raw), key) {
			t.Fatalf("empty %s must be omitted: %s", key, raw)
		}
	}
}

func TestPurchaseOrderArchiveFieldsRoundTrip(t *testing.T) {
	archivedAt := time.Date(2026, 12, 8, 3, 15, 0, 0, time.UTC)
	raw, err := json.Marshal(purchase.PurchaseOrder{
		ID:         "po_1",
		Status:     purchase_enums.PurchaseOrderStatusPartiallyReceived,
		ArchivedAt: &archivedAt,
		ArchivedBy: "staff_1",
	})
	if err != nil {
		t.Fatalf("marshal order: %v", err)
	}
	for _, key := range []string{`"archived_at":"2026-12-08T03:15:00Z"`, `"archived_by":"staff_1"`} {
		if !strings.Contains(string(raw), key) {
			t.Fatalf("archived order missing %s: %s", key, raw)
		}
	}
	var back purchase.PurchaseOrder
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal order: %v", err)
	}
	if back.ArchivedAt == nil || !back.ArchivedAt.Equal(archivedAt) || back.ArchivedBy != "staff_1" {
		t.Fatalf("archive fields did not round-trip: %s", raw)
	}
	if back.Status != purchase_enums.PurchaseOrderStatusPartiallyReceived {
		t.Fatalf("archiving must not change status: %s", raw)
	}
}

func TestPurchaseOrderWithoutArchiveFieldsDecodesUnarchived(t *testing.T) {
	var order purchase.PurchaseOrder
	if err := json.Unmarshal([]byte(`{"id":"po_1","order_number":"PO-1001","status":"CONFIRMED"}`), &order); err != nil {
		t.Fatalf("unmarshal order: %v", err)
	}
	if order.ArchivedAt != nil || order.ArchivedBy != "" {
		t.Fatalf("existing document decoded as archived: %+v", order)
	}
}
