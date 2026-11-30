package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
)

// CustomerStatusChangedEvent is emitted on the customer-events topic
// (customer.status_changed) when a retail customer's account status or its
// market changes. AggregateID is the customer number. Status is ACTIVE,
// INACTIVE, BLOCKED or CLOSED; PreviousStatus is empty on the first write.
// MarketCode and CountryCode come from the default shipping address and are
// empty when the customer has none.
//
// Consumers apply the event only when Revision is newer than the customer
// revision they hold, so a redelivered or out-of-order message cannot restore
// a stale status. It carries no contact details and no full date of birth.
type CustomerStatusChangedEvent struct {
	CustomerNumber string                `json:"customer_number"`
	PreviousStatus string                `json:"previous_status,omitempty"`
	Status         string                `json:"status"`
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	Revision       int64                 `json:"revision"`
	ChangedAt      time.Time             `json:"changed_at"`
	ChangedBy      string                `json:"changed_by,omitempty"`
	RequestID      string                `json:"request_id,omitempty"`
	// BirthMonth is the customer's birth month (1-12), never the full date
	// of birth; zero means unknown.
	BirthMonth int `json:"birth_month,omitempty"`
}
