package message_enums

// CustomerMessageEventType identifies what a customer message history entry
// records.
type CustomerMessageEventType string

const (
	CustomerMessageEventTypeCreated     CustomerMessageEventType = "created"
	CustomerMessageEventTypeEdited      CustomerMessageEventType = "edited"
	CustomerMessageEventTypeScheduled   CustomerMessageEventType = "scheduled"
	CustomerMessageEventTypeRescheduled CustomerMessageEventType = "rescheduled"
	CustomerMessageEventTypeUnscheduled CustomerMessageEventType = "unscheduled"
	CustomerMessageEventTypeSent        CustomerMessageEventType = "sent"
	CustomerMessageEventTypeResent      CustomerMessageEventType = "resent"
	CustomerMessageEventTypeDeleted     CustomerMessageEventType = "deleted"
)

// IsValid reports whether the value is a supported CustomerMessageEventType.
func (v CustomerMessageEventType) IsValid() bool {
	switch v {
	case CustomerMessageEventTypeCreated, CustomerMessageEventTypeEdited, CustomerMessageEventTypeScheduled, CustomerMessageEventTypeRescheduled, CustomerMessageEventTypeUnscheduled, CustomerMessageEventTypeSent, CustomerMessageEventTypeResent, CustomerMessageEventTypeDeleted:
		return true
	}
	return false
}

// String returns the wire value.
func (v CustomerMessageEventType) String() string { return string(v) }
