package payment

// PaymentCardChecks are the card verification results reported for the
// charge (Stripe payment_method_details.card.checks and three_d_secure).
// Values are stored as the processor returns them, e.g. pass, fail,
// unavailable or unchecked; three_d_secure_result is e.g. authenticated or
// attempt_acknowledged. Empty means not reported.
type PaymentCardChecks struct {
	CVCCheck               string `json:"cvc_check,omitempty"`
	AddressLine1Check      string `json:"address_line1_check,omitempty"`
	AddressPostalCodeCheck string `json:"address_postal_code_check,omitempty"`
	ThreeDSecureResult     string `json:"three_d_secure_result,omitempty"`
}
