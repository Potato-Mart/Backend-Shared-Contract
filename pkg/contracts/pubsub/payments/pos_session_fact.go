package payments

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
)

// POSSessionFact is Payments' immutable analytical fact for a register
// session opening or closing (analytics.pos_session_fact on payment-events).
// Action is OPENED or CLOSED. OpeningFloat is set on both; TotalsByMethod and
// CashMovements, the net cash moved in and out of the drawer outside sales,
// are set only when the session closes. The same FactID always carries the
// same content.
type POSSessionFact struct {
	FactID         string                `json:"fact_id"`
	SessionID      string                `json:"session_id"`
	RegisterCode   string                `json:"register_code"`
	DepotCode      string                `json:"depot_code,omitempty"`
	Action         string                `json:"action"`
	OpeningFloat   money.Money           `json:"opening_float"`
	TotalsByMethod []POSMethodTotal      `json:"totals_by_method,omitempty"`
	CashMovements  money.Money           `json:"cash_movements"`
	MarketCode     string                `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode `json:"country_code,omitempty"`
	FactOccurredAt time.Time             `json:"fact_occurred_at"`
}
