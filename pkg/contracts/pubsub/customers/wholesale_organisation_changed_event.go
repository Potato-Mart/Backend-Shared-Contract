package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
)

// WholesaleOrganisationChangedEvent is emitted on the customer-events topic
// (wholesale.organisation_changed) when a wholesale organisation is created or
// its status, category, tax registration or market changes. AggregateID is the
// organisation code. Status is the organisation status code (for example
// PENDING, APPROVED or SUSPENDED); PreviousStatus is empty on creation.
// ApprovedAt is absent until the organisation is first approved.
//
// Consumers apply the event only when Revision is newer than the organisation
// revision they hold. It carries no contact details.
type WholesaleOrganisationChangedEvent struct {
	OrganisationCode string                `json:"organisation_code"`
	PreviousStatus   string                `json:"previous_status,omitempty"`
	Status           string                `json:"status"`
	Category         string                `json:"category,omitempty"`
	TaxRegistered    bool                  `json:"tax_registered"`
	MarketCode       string                `json:"market_code,omitempty"`
	CountryCode      geography.CountryCode `json:"country_code,omitempty"`
	Revision         int64                 `json:"revision"`
	CreatedAt        time.Time             `json:"created_at"`
	ApprovedAt       *time.Time            `json:"approved_at,omitempty"`
	ChangedAt        time.Time             `json:"changed_at"`
}
