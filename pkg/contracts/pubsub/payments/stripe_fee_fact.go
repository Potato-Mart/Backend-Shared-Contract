package payments

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
)

// StripeFeeFact is Payments' immutable analytical fact for the processor fee
// settled on one card payment (analytics.stripe_fee_fact on payment-events).
// Gross is the charged amount, Fee the processor fee and Net what settles to
// the merchant, all in the charge currency, so Net equals Gross less Fee.
// SettledAt is when the processor reported the balance transaction. The same
// FactID always carries the same content.
type StripeFeeFact struct {
	FactID         string                `json:"fact_id"`
	PaymentID      string                `json:"payment_id"`
	OrderNumber    string                `json:"order_number,omitempty"`
	Gross          money.Money           `json:"gross"`
	Fee            money.Money           `json:"fee"`
	Net            money.Money           `json:"net"`
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	SettledAt      time.Time             `json:"settled_at"`
	FactOccurredAt time.Time             `json:"fact_occurred_at"`
}
