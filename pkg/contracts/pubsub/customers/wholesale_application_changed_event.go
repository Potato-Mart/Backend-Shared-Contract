package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
)

// WholesaleApplicationChangedEvent is emitted on the customer-events topic
// (wholesale.application_changed) when a wholesale application is submitted
// or decided. AggregateID is the application id. Status is SUBMITTED,
// APPROVED or REJECTED; PreviousStatus is empty on submission.
// OrganisationCode is empty until an approval creates the organisation.
//
// Consumers apply the event only when Revision is newer than the application
// revision they hold. It carries no applicant contact details.
type WholesaleApplicationChangedEvent struct {
	ApplicationID    string                `json:"application_id"`
	OrganisationCode string                `json:"organisation_code,omitempty"`
	PreviousStatus   string                `json:"previous_status,omitempty"`
	Status           string                `json:"status"`
	MarketCode       string                `json:"market_code,omitempty"`
	CountryCode      geography.CountryCode `json:"country_code,omitempty"`
	Revision         int64                 `json:"revision"`
	ChangedAt        time.Time             `json:"changed_at"`
	ChangedBy        string                `json:"changed_by,omitempty"`
}
