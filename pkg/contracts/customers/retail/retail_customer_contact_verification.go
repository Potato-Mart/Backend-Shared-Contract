package retail

import "time"

// RetailCustomerContactVerification records that a staff member confirmed one
// contact of a retail customer who has no Identity sign-in, for example by
// calling the number or replying from the address on file.
//
// Value is the email address or phone number that was confirmed, so the record
// only vouches for that exact contact: Customers clears the record when the
// contact changes. VerifiedBy is the staff user ID and VerifiedByEmail its
// optional email. Reason is the staff note (at most 500 characters) and
// RequestID correlates the staff request. Every member is omitted when empty.
type RetailCustomerContactVerification struct {
	Value           string     `json:"value,omitempty"`
	VerifiedAt      *time.Time `json:"verified_at,omitempty"`
	VerifiedBy      string     `json:"verified_by,omitempty"`
	VerifiedByEmail string     `json:"verified_by_email,omitempty"`
	Reason          string     `json:"reason,omitempty"`
	RequestID       string     `json:"request_id,omitempty"`
}
