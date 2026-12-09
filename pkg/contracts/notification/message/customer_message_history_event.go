package message

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
)

// CustomerMessageHistoryEvent is one entry in a customer message's history.
//
// ID is unique within the message. Actor is the staff email address of the
// person who acted; for a send the scheduler starts, it is the person who
// scheduled it. At is a UTC instant.
//
// ChangedFields is set on edited events and lists what the edit changed, each
// key once. Detail is an optional short human-readable note, such as the new
// time of a rescheduled message. RecipientCount is set on scheduled, sent and
// resent events: the audience count when the message was scheduled, or the
// number of recipients the run covered.
type CustomerMessageHistoryEvent struct {
	ID             string                                 `json:"id"`
	Type           message_enums.CustomerMessageEventType `json:"type"`
	Actor          string                                 `json:"actor"`
	At             time.Time                              `json:"at"`
	ChangedFields  []message_enums.CustomerMessageField   `json:"changed_fields,omitempty"`
	Detail         string                                 `json:"detail,omitempty"`
	RecipientCount int                                    `json:"recipient_count,omitempty"`
}
