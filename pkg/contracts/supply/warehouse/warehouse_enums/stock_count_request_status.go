package warehouse_enums

// StockCountRequestStatus is the lifecycle of a stock count request: a count
// a staff member submits for office approval instead of applying it at once.
// A PENDING request becomes APPROVED (its lines were judged and the found
// differences applied where allowed), REJECTED (nothing applied) or CANCELLED
// (withdrawn by the requester while pending).
type StockCountRequestStatus string

const (
	StockCountRequestStatusPending   StockCountRequestStatus = "PENDING"
	StockCountRequestStatusApproved  StockCountRequestStatus = "APPROVED"
	StockCountRequestStatusRejected  StockCountRequestStatus = "REJECTED"
	StockCountRequestStatusCancelled StockCountRequestStatus = "CANCELLED"
)

func (s StockCountRequestStatus) IsValid() bool {
	switch s {
	case StockCountRequestStatusPending, StockCountRequestStatusApproved, StockCountRequestStatusRejected, StockCountRequestStatusCancelled:
		return true
	}
	return false
}

func (s StockCountRequestStatus) String() string { return string(s) }
