package orders_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/commerce/commerce_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order/order_enums"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/orders"
)

func TestOrderStatusChangedEventChannelIsOptional(t *testing.T) {
	at := time.Date(2026, 12, 17, 1, 2, 3, 0, time.UTC)
	imported := event.OrderStatusChangedEvent{
		OrderID: "o-1", OrderNumber: "SO-1", Status: order_enums.SalesOrderStatus("completed"), ChangedAt: at,
		Channel: commerce_enums.OrderTypeImport,
	}
	payload, err := json.Marshal(imported)
	if err != nil {
		t.Fatalf("marshal order.status_changed payload: %v", err)
	}
	if !strings.Contains(string(payload), `"channel":"import"`) {
		t.Fatalf("order.status_changed JSON has no channel: %s", payload)
	}
	var decoded event.OrderStatusChangedEvent
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode order.status_changed payload: %v", err)
	}
	if decoded != imported || !decoded.Channel.IsValid() {
		t.Fatalf("order.status_changed round trip = %+v, want %+v", decoded, imported)
	}

	imported.Channel = ""
	legacy, err := json.Marshal(imported)
	if err != nil {
		t.Fatalf("marshal order.status_changed payload without a channel: %v", err)
	}
	if strings.Contains(string(legacy), `"channel"`) {
		t.Fatalf("order.status_changed must omit an unknown channel: %s", legacy)
	}
}
