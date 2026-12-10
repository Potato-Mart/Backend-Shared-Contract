package retail

// RetailCustomerStaffVerification holds the staff confirmations of a retail
// customer's contacts, kept by Customers for customers without an Identity
// sign-in. Email and Phone are each absent until staff confirm that contact
// and are cleared when that contact changes.
//
// When the customer later claims the profile, Customers passes the confirmed
// value and time to Identity, which marks its own user's email or phone as
// verified only when the claimed contact equals Value.
type RetailCustomerStaffVerification struct {
	Email *RetailCustomerContactVerification `json:"email,omitempty"`
	Phone *RetailCustomerContactVerification `json:"phone,omitempty"`
}
