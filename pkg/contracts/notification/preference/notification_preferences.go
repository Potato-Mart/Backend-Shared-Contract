package preference

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
)

// NotificationPreferences is the latest-state preference-centre aggregate,
// not the legal system of record. UserID is required. When present, AccountID
// and CustomerNumber must resolve to that same user; services enforce that
// identity invariant.
type NotificationPreferences struct {
	ID             string                          `json:"id"`
	UserID         string                          `json:"user_id"`
	AccountID      string                          `json:"account_id,omitempty"`
	CustomerNumber string                          `json:"customer_number,omitempty"`
	Channels       []NotificationChannelPreference `json:"channels,omitempty"`
	Consents       []NotificationChannelConsent    `json:"consents,omitempty"`
	Revision       int64                           `json:"revision"`
	// Personalisation is the customer's consent to personalised
	// recommendations. Absent means no answer was recorded, which services
	// treat as not granted.
	Personalisation *PersonalisationConsent `json:"personalisation,omitempty"`

	audit.AuditFields
	security.DataProtectionFields
}
