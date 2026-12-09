package message_enums

// CustomerMessageRunStatus is the state of one delivery run: queued before it
// starts handing messages to providers, sending while it does, completed when
// every recipient was handled, failed when the run stopped early.
type CustomerMessageRunStatus string

const (
	CustomerMessageRunStatusQueued    CustomerMessageRunStatus = "queued"
	CustomerMessageRunStatusSending   CustomerMessageRunStatus = "sending"
	CustomerMessageRunStatusCompleted CustomerMessageRunStatus = "completed"
	CustomerMessageRunStatusFailed    CustomerMessageRunStatus = "failed"
)

// IsValid reports whether the value is a supported CustomerMessageRunStatus.
func (v CustomerMessageRunStatus) IsValid() bool {
	switch v {
	case CustomerMessageRunStatusQueued, CustomerMessageRunStatusSending, CustomerMessageRunStatusCompleted, CustomerMessageRunStatusFailed:
		return true
	}
	return false
}

// String returns the wire value.
func (v CustomerMessageRunStatus) String() string { return string(v) }
