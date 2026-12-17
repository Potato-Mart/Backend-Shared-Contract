package enums_test

import (
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/pricing/task_enums"
)

func TestTaskEnums(t *testing.T) {
	assertStringEnums(t, []enumCase{
		{
			name:    "task_enums.TaskPeriod",
			valid:   []stringEnum{task_enums.TaskPeriodDaily, task_enums.TaskPeriodWeekly, task_enums.TaskPeriodMonthly},
			invalid: task_enums.TaskPeriod("__invalid__"),
		},
		{
			name:    "task_enums.TaskRewardKind",
			valid:   []stringEnum{task_enums.TaskRewardKindPoints, task_enums.TaskRewardKindCoupon, task_enums.TaskRewardKindUploadCredit},
			invalid: task_enums.TaskRewardKind("__invalid__"),
		},
		{
			name:    "task_enums.TaskRewardStatus",
			valid:   []stringEnum{task_enums.TaskRewardStatusReady, task_enums.TaskRewardStatusPaid},
			invalid: task_enums.TaskRewardStatus("__invalid__"),
		},
	})
}
