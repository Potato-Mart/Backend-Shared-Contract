package notification

import (
	"time"
)

// PersonalisationConsentChangedEvent is emitted on the customer-events topic
// (notification.personalisation_consent_changed) when a retail customer grants
// or withdraws consent to personalised recommendations. AggregateID is the
// customer number. Granted false is a withdrawal: a consumer stops
// personalising for the customer from that point.
//
// Consumers apply the event only when Revision is newer than the preference
// revision they hold.
type PersonalisationConsentChangedEvent struct {
	CustomerNumber string    `json:"customer_number"`
	Granted        bool      `json:"granted"`
	PolicyVersion  string    `json:"policy_version,omitempty"`
	Source         string    `json:"source,omitempty"`
	Revision       int64     `json:"revision"`
	ChangedAt      time.Time `json:"changed_at"`
}
