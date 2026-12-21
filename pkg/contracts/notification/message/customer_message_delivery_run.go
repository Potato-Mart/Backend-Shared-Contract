package message

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
)

// CustomerMessageDeliveryRun is one send or resend of a customer message, with
// that run's own counts.
//
// RunID is unique within the message. A send run (Kind send) always has Scope
// all; a resend repeats the message to every recipient it was sent to (all)
// or only to the recipients whose latest outcome failed (failed). StartedAt
// and CompletedAt are UTC instants; CompletedAt is set once Status is
// completed or failed.
//
// ByChannel splits the run's counts by channel, in the message's channel
// order, like CustomerMessageDeliverySummary.ByChannel. It is empty for runs
// written before v53.94.0.
type CustomerMessageDeliveryRun struct {
	RunID       string                                 `json:"run_id"`
	Kind        message_enums.CustomerMessageRunKind   `json:"kind"`
	Scope       message_enums.CustomerMessageRunScope  `json:"scope"`
	StartedAt   time.Time                              `json:"started_at"`
	CompletedAt *time.Time                             `json:"completed_at,omitempty"`
	Status      message_enums.CustomerMessageRunStatus `json:"status"`

	CustomerMessageDeliveryCounts

	ByChannel []CustomerMessageChannelCounts `json:"by_channel,omitempty"`
}
