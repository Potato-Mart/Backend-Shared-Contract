package warehouse_enums

// StockCountRequestLineResult is the outcome of one line of a stock count
// request. Every line is PENDING until the request is decided; approval marks
// each line APPLIED (its found difference was applied to current stock) or
// REFUSED (with a refusal reason), so one request can end APPROVED with some
// lines refused.
type StockCountRequestLineResult string

const (
	StockCountRequestLineResultPending StockCountRequestLineResult = "PENDING"
	StockCountRequestLineResultApplied StockCountRequestLineResult = "APPLIED"
	StockCountRequestLineResultRefused StockCountRequestLineResult = "REFUSED"
)

func (r StockCountRequestLineResult) IsValid() bool {
	switch r {
	case StockCountRequestLineResultPending, StockCountRequestLineResultApplied, StockCountRequestLineResultRefused:
		return true
	}
	return false
}

func (r StockCountRequestLineResult) String() string { return string(r) }
