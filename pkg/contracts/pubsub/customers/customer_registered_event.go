package customers

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"
)

// CustomerRegisteredEvent is emitted on the customer-events topic when a
// retail customer profile is created (self-registration or the identity
// ensure-profile path). AggregateID is the customer number. Deliberately
// carries no PII (no name/email/phone).
type CustomerRegisteredEvent struct {
	CustomerID        string                                 `json:"customer_id"`
	CustomerNumber    string                                 `json:"customer_number"`
	UserID            string                                 `json:"user_id,omitempty"`
	AccountID         string                                 `json:"account_id,omitempty"`
	AcquisitionSource retail_enums.CustomerAcquisitionSource `json:"acquisition_source,omitempty"`
	RegisteredAt      time.Time                              `json:"registered_at"`
	RequestID         string                                 `json:"request_id,omitempty"`
	// Status is the customer's account status (ACTIVE, INACTIVE, BLOCKED or
	// CLOSED). MarketCode and CountryCode come from the default shipping
	// address and are empty when the customer has none. Revision is the
	// customer revision this event announces; consumers apply it only when it
	// is newer than the revision they hold.
	Status      string                `json:"status,omitempty"`
	MarketCode  string                `json:"market_code,omitempty"`
	CountryCode geography.CountryCode `json:"country_code,omitempty"`
	Revision    int64                 `json:"revision,omitempty"`
	// BirthMonth is the customer's birth month (1-12), never the full date
	// of birth; zero means unknown.
	BirthMonth int `json:"birth_month,omitempty"`
}
