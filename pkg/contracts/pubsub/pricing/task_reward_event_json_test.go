package pricing_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/pricing"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/pricing/task_enums"
)

func TestTaskRewardChangedEventJSONShape(t *testing.T) {
	at := time.Date(2026, 12, 17, 1, 2, 3, 0, time.UTC)
	for _, test := range []struct {
		name  string
		value event.TaskRewardChangedEvent
		want  string
	}{
		{
			name: "points ready to claim",
			value: event.TaskRewardChangedEvent{
				AwardID: "task:daily-post:2026-12-17:RC-1", CustomerNumber: "RC-1", TaskID: "daily-post",
				TaskNames: []localization.LocalizedName{{Language: "en", Name: "Post a photo"}},
				Period:    task_enums.TaskPeriodDaily, PeriodKey: "2026-12-17",
				Status: task_enums.TaskRewardStatusReady, RewardKind: task_enums.TaskRewardKindPoints,
				RewardQuantity: 10, OccurredAt: at,
			},
			want: `{"award_id":"task:daily-post:2026-12-17:RC-1","customer_number":"RC-1","task_id":"daily-post","task_names":[{"language":"en","name":"Post a photo"}],"period":"DAILY","period_key":"2026-12-17","status":"READY","reward_kind":"POINTS","reward_quantity":10,"occurred_at":"2026-12-17T01:02:03Z"}`,
		},
		{
			name: "milestone coupon paid",
			value: event.TaskRewardChangedEvent{
				AwardID: "milestone:week-5:2026-W51:RC-1", CustomerNumber: "RC-1", MilestoneID: "week-5",
				Period: task_enums.TaskPeriodWeekly, PeriodKey: "2026-W51",
				Status: task_enums.TaskRewardStatusPaid, RewardKind: task_enums.TaskRewardKindCoupon,
				RewardQuantity: 1, CouponCode: "BITES51", OccurredAt: at,
			},
			want: `{"award_id":"milestone:week-5:2026-W51:RC-1","customer_number":"RC-1","milestone_id":"week-5","period":"WEEKLY","period_key":"2026-W51","status":"PAID","reward_kind":"COUPON","reward_quantity":1,"coupon_code":"BITES51","occurred_at":"2026-12-17T01:02:03Z"}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			payload, err := json.Marshal(test.value)
			if err != nil {
				t.Fatalf("marshal task.reward_changed payload: %v", err)
			}
			if got := string(payload); got != test.want {
				t.Fatalf("task.reward_changed JSON = %s, want %s", got, test.want)
			}
			var decoded event.TaskRewardChangedEvent
			if err := json.Unmarshal(payload, &decoded); err != nil {
				t.Fatalf("decode task.reward_changed payload: %v", err)
			}
			if !reflect.DeepEqual(decoded, test.value) {
				t.Fatalf("task.reward_changed round trip = %+v, want %+v", decoded, test.value)
			}
		})
	}
}

func TestUploadCreditGrantedEventJSONShape(t *testing.T) {
	value := event.UploadCreditGrantedEvent{
		AwardID: "task:weekly-order:2026-W51:RC-1", CustomerNumber: "RC-1", Credits: 2,
		OccurredAt: time.Date(2026, 12, 17, 1, 2, 3, 0, time.UTC),
	}
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal task.upload_credit_granted payload: %v", err)
	}
	const want = `{"award_id":"task:weekly-order:2026-W51:RC-1","customer_number":"RC-1","credits":2,"occurred_at":"2026-12-17T01:02:03Z"}`
	if got := string(payload); got != want {
		t.Fatalf("task.upload_credit_granted JSON = %s, want %s", got, want)
	}
	var decoded event.UploadCreditGrantedEvent
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode task.upload_credit_granted payload: %v", err)
	}
	if !reflect.DeepEqual(decoded, value) {
		t.Fatalf("task.upload_credit_granted round trip = %+v, want %+v", decoded, value)
	}
}
