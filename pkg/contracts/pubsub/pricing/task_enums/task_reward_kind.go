package task_enums

// TaskRewardKind is what a customer task reward gives.
type TaskRewardKind string

const (
	TaskRewardKindPoints       TaskRewardKind = "POINTS"
	TaskRewardKindCoupon       TaskRewardKind = "COUPON"
	TaskRewardKindUploadCredit TaskRewardKind = "UPLOAD_CREDIT"
)

// IsValid reports whether k is a known TaskRewardKind.
func (k TaskRewardKind) IsValid() bool {
	switch k {
	case TaskRewardKindPoints, TaskRewardKindCoupon, TaskRewardKindUploadCredit:
		return true
	}
	return false
}

// String returns the wire value for k.
func (k TaskRewardKind) String() string { return string(k) }
