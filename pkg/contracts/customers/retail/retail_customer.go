package retail

import (
	commonidentity "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/identity"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/preference"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping"
)

// RetailCustomer is the grouped business profile for a retailCustomer
// account/persona. Portal admission is controlled by identity.AccountType and
// identity.PortalAccess, not by this profile.
type RetailCustomer struct {
	ID             string `json:"id"`
	CustomerNumber string `json:"customer_number,omitempty"`
	commonidentity.IdentityLink
	// ReservedAccountID is the account id Customers reserves for a profile
	// that staff created without a sign-in, so orders can be placed for it
	// before the customer first signs in. It is never a sign-in: AccountID
	// stays empty until a login claims the profile, and the reserved id then
	// stays as it was. Identity creates the claiming account with this id
	// when it can. Empty on profiles created already linked.
	ReservedAccountID string `json:"reserved_account_id,omitempty"`
	BasicInfo             RetailCustomerBasicInfo                      `json:"basic_info"`
	Lifecycle             RetailCustomerLifecycle                      `json:"lifecycle"`
	Management            RetailCustomerManagementProfile              `json:"management"`
	ReceiptPreferences    *preference.RetailCustomerReceiptPreferences `json:"receipt_preferences,omitempty"`
	Commerce              RetailCustomerCommerceProfile                `json:"commerce"`
	Referral              *RetailCustomerReferralProfile               `json:"referral,omitempty"`
	ProfileCompletion     *RetailCustomerProfileCompletion             `json:"profile_completion,omitempty"`
	StaffVerification     *RetailCustomerStaffVerification             `json:"staff_verification,omitempty"`
	DefaultShipping       *party.ContactAddress                        `json:"default_shipping,omitempty"`
	DefaultBilling        *party.ContactAddress                        `json:"default_billing,omitempty"`
	BillingSameAsDelivery bool                                         `json:"billing_same_as_delivery"`
	PreferredDeliverySlot *shipping.PreferredDeliverySlot              `json:"preferred_delivery_slot,omitempty"`
	ShippingAddresses     []party.ContactAddress                       `json:"shipping_addresses,omitempty"`
	History               []security.HistoryEntry                      `json:"history,omitempty"`

	audit.AuditFields
	security.DataProtectionFields
}
