package warehouse_enums

// StockCountRequestLineOutcome is the outcome of one line of a stock count
// request. Every line is PENDING until the request is decided; approval marks
// each line APPLIED (its found difference was applied to current stock) or
// REFUSED (with a refusal reason), so one request can end APPROVED with some
// lines refused.
type StockCountRequestLineOutcome string

const (
	StockCountRequestLineOutcomePending StockCountRequestLineOutcome = "PENDING"
	StockCountRequestLineOutcomeApplied StockCountRequestLineOutcome = "APPLIED"
	StockCountRequestLineOutcomeRefused StockCountRequestLineOutcome = "REFUSED"
)

func (r StockCountRequestLineOutcome) IsValid() bool {
	switch r {
	case StockCountRequestLineOutcomePending, StockCountRequestLineOutcomeApplied, StockCountRequestLineOutcomeRefused:
		return true
	}
	return false
}

func (r StockCountRequestLineOutcome) String() string { return string(r) }
