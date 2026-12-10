package payments

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
)

// PaymentFact is the immutable analytical projection of a payment event.
type PaymentFact struct {
	FactID      string      `json:"fact_id"`
	PaymentID   string      `json:"payment_id"`
	OrderNumber string      `json:"order_number"`
	Method      string      `json:"method,omitempty"`
	Status      string      `json:"status"`
	Amount      money.Money `json:"amount"`
	// MarketCode and CountryCode are the denormalized geography the event
	// belongs to. Empty values provide no geographic evidence; a consumer
	// that persists a geographically scoped record must fail closed rather
	// than defaulting them.
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	FactOccurredAt time.Time             `json:"fact_occurred_at"`
	// DepotCode is the depot that took the payment, RetailCustomerNumber the
	// paying retail customer, and POSSessionID and RegisterCode the register
	// session for an in-store payment. All are empty when not applicable.
	DepotCode            string `json:"depot_code,omitempty"`
	RetailCustomerNumber string `json:"retail_customer_number,omitempty"`
	POSSessionID         string `json:"pos_session_id,omitempty"`
	RegisterCode         string `json:"register_code,omitempty"`
	// FailureCategory is the customer-safe category of a failed payment
	// (declined, insufficient_funds, authentication_failed, expired_card,
	// incorrect_details, processing_error); empty for other statuses.
	FailureCategory string `json:"failure_category,omitempty"`
}
