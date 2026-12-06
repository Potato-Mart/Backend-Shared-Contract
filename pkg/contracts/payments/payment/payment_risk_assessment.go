package payment

// PaymentRiskAssessment is the processor's risk outcome for the charge
// (Stripe outcome). Values are stored as the processor returns them, e.g.
// level normal, elevated or highest and network_status approved_by_network.
// Score is nil when the processor does not report one.
type PaymentRiskAssessment struct {
	Level         string `json:"level,omitempty"`
	Score         *int   `json:"score,omitempty"`
	SellerMessage string `json:"seller_message,omitempty"`
	NetworkStatus string `json:"network_status,omitempty"`
}
