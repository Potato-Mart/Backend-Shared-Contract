package task_enums

// TaskRewardStatus is the state a task reward has reached.
type TaskRewardStatus string

const (
	// TaskRewardStatusReady means the customer can claim the reward.
	TaskRewardStatusReady TaskRewardStatus = "READY"
	// TaskRewardStatusPaid means Pricing has granted the reward.
	TaskRewardStatusPaid TaskRewardStatus = "PAID"
)

// IsValid reports whether s is a known TaskRewardStatus.
func (s TaskRewardStatus) IsValid() bool {
	switch s {
	case TaskRewardStatusReady, TaskRewardStatusPaid:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s TaskRewardStatus) String() string { return string(s) }
