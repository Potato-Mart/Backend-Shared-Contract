package message_enums

// CustomerMessageStatus is the lifecycle state of a customer message. A draft
// is editable; scheduled waits for its scheduled_at; sending has a send run in
// progress; sent finished its first send run; failed means the first send run
// could not complete. Resends do not change a sent message's status.
type CustomerMessageStatus string

const (
	CustomerMessageStatusDraft     CustomerMessageStatus = "draft"
	CustomerMessageStatusScheduled CustomerMessageStatus = "scheduled"
	CustomerMessageStatusSending   CustomerMessageStatus = "sending"
	CustomerMessageStatusSent      CustomerMessageStatus = "sent"
	CustomerMessageStatusFailed    CustomerMessageStatus = "failed"
)

// IsValid reports whether the value is a supported CustomerMessageStatus.
func (v CustomerMessageStatus) IsValid() bool {
	switch v {
	case CustomerMessageStatusDraft, CustomerMessageStatusScheduled, CustomerMessageStatusSending, CustomerMessageStatusSent, CustomerMessageStatusFailed:
		return true
	}
	return false
}

// String returns the wire value.
func (v CustomerMessageStatus) String() string { return string(v) }
