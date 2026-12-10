package notification

import (
	"time"
)

// MessageDeliveryFact is Notification's immutable analytical fact for one
// customer message delivery outcome to one recipient
// (analytics.message_delivery_fact on notification-events). MessageCode is
// the customer message code and RunID the send or resend run that produced
// the outcome. Channel is email or push.
//
// Outcome is one of:
//   - sent: the message was handed to the email or push provider;
//   - failed: the provider refused the message or the hand-off failed;
//   - skipped: Notification did not send, because consent or contact details
//     did not allow the channel;
//   - delivered: the provider reported delivery to the recipient;
//   - bounced: the recipient's mail server rejected the email;
//   - dropped: the provider dropped the email without trying to deliver it;
//   - complained: the recipient marked the email as spam.
//
// Reason is a short machine-readable cause for failed, skipped, bounced or
// dropped outcomes, and is empty otherwise.
//
// RecipientKey is an HMAC of Notification's recipient row id. It is
// pseudonymous and lets a consumer join a recipient's delivery and engagement
// facts for one message; it is never a customer number, email address or user
// id. The same FactID always carries the same content.
type MessageDeliveryFact struct {
	FactID         string    `json:"fact_id"`
	CountryCode    string    `json:"country_code"`
	MessageCode    string    `json:"message_code"`
	RunID          string    `json:"run_id"`
	RecipientKey   string    `json:"recipient_key"`
	Channel        string    `json:"channel"`
	Outcome        string    `json:"outcome"`
	Reason         string    `json:"reason,omitempty"`
	FactOccurredAt time.Time `json:"fact_occurred_at"`
}
