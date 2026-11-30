package payments

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
)

// RefundRequestFact is Payments' immutable analytical fact for one refund
// request outcome (analytics.refund_request_fact on refund-events). Outcome is
// REQUESTED, APPROVED, REJECTED or CANCELLED; Amount is the requested amount.
// An approved request is executed separately and reported by RefundFact with
// the same RequestID. The same FactID always carries the same content.
type RefundRequestFact struct {
	FactID         string                `json:"fact_id"`
	RequestID      string                `json:"request_id"`
	OrderNumber    string                `json:"order_number"`
	Outcome        string                `json:"outcome"`
	Amount         money.Money           `json:"amount"`
	Source         string                `json:"source,omitempty"`
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	FactOccurredAt time.Time             `json:"fact_occurred_at"`
}
