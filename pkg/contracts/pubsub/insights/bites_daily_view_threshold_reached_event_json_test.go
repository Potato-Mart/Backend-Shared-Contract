package insights_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/insights"
)

func TestBitesDailyViewThresholdReachedEventJSONShape(t *testing.T) {
	value := event.BitesDailyViewThresholdReachedEvent{
		CustomerNumber: "RC-1",
		BusinessDate:   "2026-12-17",
		Threshold:      20,
		ViewCount:      23,
		OccurredAt:     time.Date(2026, 12, 17, 1, 2, 3, 0, time.UTC),
	}
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal bites.daily_view_threshold_reached payload: %v", err)
	}
	const want = `{"customer_number":"RC-1","business_date":"2026-12-17","threshold":20,"view_count":23,"occurred_at":"2026-12-17T01:02:03Z"}`
	if got := string(payload); got != want {
		t.Fatalf("bites.daily_view_threshold_reached JSON = %s, want %s", got, want)
	}
	var decoded event.BitesDailyViewThresholdReachedEvent
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode bites.daily_view_threshold_reached payload: %v", err)
	}
	if !reflect.DeepEqual(decoded, value) {
		t.Fatalf("bites.daily_view_threshold_reached round trip = %+v, want %+v", decoded, value)
	}
}
