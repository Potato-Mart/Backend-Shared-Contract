package wholesale

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/wholesale/wholesale_enums"
)

// WholesaleOrganisation represents an approved or prospective B2B organisation
// and is the canonical wholesale customer/business account. People who act for
// the organisation are represented by OrganisationAccess records.
//
// MarketCode and CountryCode are the denormalized trading market and country of
// the organisation, carried so a geographically scoped staff query is a plain
// indexed match.
type WholesaleOrganisation struct {
	party.OrganisationDetail

	PrincipalUserID             string                                        `json:"principal_user_id,omitempty"`
	PrincipalAccountID          string                                        `json:"principal_account_id,omitempty"`
	PrimaryAuthIdentityID       string                                        `json:"primary_auth_identity_id,omitempty"`
	AuthIdentityIDs             []string                                      `json:"auth_identity_ids,omitempty"`
	PrimaryOrganisationAccessID string                                        `json:"primary_organisation_access_id,omitempty"`
	MarketCode                  string                                        `json:"market_code,omitempty"`
	CountryCode                 geography.CountryCode                         `json:"country_code,omitempty"`
	Category                    wholesale_enums.WholesaleOrganisationCategory `json:"category,omitempty"`
	Status                      wholesale_enums.WholesaleOrganisationStatus   `json:"status"`
	Approval                    *audit.LifecycleAction                        `json:"approval,omitempty"`
	Suspension                  *audit.LifecycleAction                        `json:"suspension,omitempty"`
	Rejection                   *audit.LifecycleAction                        `json:"rejection,omitempty"`
	Closure                     *audit.LifecycleAction                        `json:"closure,omitempty"`
	// DefaultOrderNote is the standing order note staff keep for the
	// organisation, for example unloading instructions. Admin fills it into a
	// new staff order. Customers limits it to 500 characters. In a write, absent
	// leaves the stored note unchanged and an empty string clears it; in a read,
	// both mean there is no note. It can name a person or a phone number, so it
	// is protected like the contact fields, and it is for staff only: never
	// return it to the organisation's own buyers.
	DefaultOrderNote *string `json:"default_order_note,omitempty"`

	audit.AuditFields
	security.DataProtectionFields
}
