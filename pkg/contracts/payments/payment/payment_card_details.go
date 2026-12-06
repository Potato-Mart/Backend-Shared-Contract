package payment

// PaymentCardDetails is the processor's description of the card that paid,
// copied from the charge (Stripe payment_method_details.card). Values are
// stored exactly as the processor returns them; every field is optional.
// It never holds the full card number, expiry or CVC.
type PaymentCardDetails struct {
	// Brand is the card network, e.g. visa, mastercard, amex.
	Brand string `json:"brand,omitempty"`
	// Last4 is the last four digits of the card number.
	Last4 string `json:"last4,omitempty"`
	// Funding is credit, debit, prepaid or unknown.
	Funding string `json:"funding,omitempty"`
	// Country is the issuing country as a two-letter ISO code.
	Country string `json:"country,omitempty"`
	// Wallet is apple_pay or google_pay when the card was presented through
	// a wallet, and empty otherwise.
	Wallet string `json:"wallet,omitempty"`
}
