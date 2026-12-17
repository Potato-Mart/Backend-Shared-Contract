package pricing

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/pricing/task_enums"
)

// TaskRewardChangedEvent is task.reward_changed event_version v1, published by
// Pricing on storefront-events after a customer's task reward becomes ready to
// claim or is paid. AggregateID is the CustomerNumber. Notification uses it to
// tell the customer. A reward paid without a claim step publishes PAID only.
type TaskRewardChangedEvent struct {
	// AwardID is deterministic: the same task or milestone, period and
	// customer always produce the same ID, however often Pricing retries.
	// AwardID and Status together are the dedupe key.
	AwardID        string `json:"award_id"`
	CustomerNumber string `json:"customer_number"`
	// TaskID is the completed task. It is empty when the reward is for a
	// milestone or a full-day bonus, which MilestoneID names instead.
	TaskID      string `json:"task_id,omitempty"`
	MilestoneID string `json:"milestone_id,omitempty"`
	// TaskNames are the task's or milestone's localized names.
	TaskNames []localization.LocalizedName `json:"task_names,omitempty"`
	Period    task_enums.TaskPeriod        `json:"period"`
	// PeriodKey is the Melbourne period: 2026-12-16, 2026-W51 or 2026-12.
	PeriodKey  string                      `json:"period_key"`
	Status     task_enums.TaskRewardStatus `json:"status"`
	RewardKind task_enums.TaskRewardKind   `json:"reward_kind"`
	// RewardQuantity is the points or upload credits given, and 1 for a
	// coupon.
	RewardQuantity int64 `json:"reward_quantity"`
	// CouponCode is the issued coupon, set only once a coupon reward is paid.
	CouponCode string    `json:"coupon_code,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}
