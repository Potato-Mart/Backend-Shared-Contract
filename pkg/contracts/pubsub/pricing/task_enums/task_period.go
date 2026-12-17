package task_enums

// TaskPeriod is how often a customer task starts again. Periods follow
// Melbourne calendar days, weeks and months.
type TaskPeriod string

const (
	TaskPeriodDaily   TaskPeriod = "DAILY"
	TaskPeriodWeekly  TaskPeriod = "WEEKLY"
	TaskPeriodMonthly TaskPeriod = "MONTHLY"
)

// IsValid reports whether p is a known TaskPeriod.
func (p TaskPeriod) IsValid() bool {
	switch p {
	case TaskPeriodDaily, TaskPeriodWeekly, TaskPeriodMonthly:
		return true
	}
	return false
}

// String returns the wire value for p.
func (p TaskPeriod) String() string { return string(p) }
