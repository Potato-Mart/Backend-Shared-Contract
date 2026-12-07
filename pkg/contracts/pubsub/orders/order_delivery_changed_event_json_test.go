package orders_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping/shipping_enums"
	orders "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/orders"
)

func TestOrderDeliveryChangedEventCarriesBothWindowsAndOverrideIdentity(t *testing.T) {
	previousStart := time.Date(2026, 12, 8, 22, 0, 0, 0, time.UTC)
	previousEnd := time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)
	revisedStart := time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	revisedEnd := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
	event := orders.OrderDeliveryChangedEvent{
		OrderID: "order_1", OrderNumber: "SO-1",
		RetailCustomerNumber: "customer_1", MarketCode: "AU", CountryCode: "AU", DepotCode: "depot_1",
		DeliveryMethod: shipping_enums.DeliveryMethodOutsourced,
		Previous: orders.OrderDeliveryWindow{
			DeliveryDate: "2026-12-09", StartAt: &previousStart, EndAt: &previousEnd, Timezone: "Australia/Melbourne",
		},
		Revised: orders.OrderDeliveryWindow{
			DeliveryDate: "2026-12-10", StartAt: &revisedStart, EndAt: &revisedEnd, Timezone: "Australia/Melbourne",
		},
		ChangedAt:   time.Date(2026, 12, 7, 3, 4, 5, 0, time.UTC),
		OverrideKey: "override_1",
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{
		`"order_number":"SO-1"`, `"retail_customer_number":"customer_1"`, `"delivery_method":"outsourced"`,
		`"previous":{"delivery_date":"2026-12-09","start_at":"2026-12-08T22:00:00Z","end_at":"2026-12-09T01:00:00Z","timezone":"Australia/Melbourne"}`,
		`"revised":{"delivery_date":"2026-12-10","start_at":"2026-12-09T22:00:00Z","end_at":"2026-12-10T01:00:00Z","timezone":"Australia/Melbourne"}`,
		`"changed_at":"2026-12-07T03:04:05Z"`, `"override_key":"override_1"`,
	} {
		if !strings.Contains(string(encoded), field) {
			t.Errorf("delivery changed event is missing %s: %s", field, encoded)
		}
	}
	for _, forbidden := range []string{`"organisation_access_id"`, `"notify_customer"`, `"shipping_amount"`, `"delivery_company"`} {
		if strings.Contains(string(encoded), forbidden) {
			t.Errorf("delivery changed event exposed %s: %s", forbidden, encoded)
		}
	}
	var decoded orders.OrderDeliveryChangedEvent
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.OverrideKey != "override_1" || decoded.Revised.DeliveryDate != "2026-12-10" ||
		decoded.Revised.StartAt == nil || !decoded.Revised.StartAt.Equal(revisedStart) ||
		decoded.Previous.EndAt == nil || !decoded.Previous.EndAt.Equal(previousEnd) {
		t.Fatalf("delivery changed evidence changed: %+v", decoded)
	}
}

func TestOrderDeliveryChangedEventOmitsAbsentWindowParts(t *testing.T) {
	encoded, err := json.Marshal(orders.OrderDeliveryChangedEvent{
		OrderID: "order_1", OrderNumber: "SO-1", OrganisationAccessID: "org_access_1",
		Previous:    orders.OrderDeliveryWindow{DeliveryDate: "2026-12-09"},
		Revised:     orders.OrderDeliveryWindow{DeliveryDate: "2026-12-10"},
		ChangedAt:   time.Date(2026, 12, 7, 3, 4, 5, 0, time.UTC),
		OverrideKey: "override_2",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(encoded)
	for _, field := range []string{`"organisation_access_id":"org_access_1"`, `"previous":{"delivery_date":"2026-12-09"}`, `"revised":{"delivery_date":"2026-12-10"}`} {
		if !strings.Contains(got, field) {
			t.Errorf("date-only delivery change is missing %s: %s", field, got)
		}
	}
	for _, absent := range []string{`"start_at"`, `"end_at"`, `"timezone"`, `"retail_customer_number"`, `"delivery_method"`, `"market_code"`} {
		if strings.Contains(got, absent) {
			t.Errorf("date-only delivery change should omit %s: %s", absent, got)
		}
	}
}
