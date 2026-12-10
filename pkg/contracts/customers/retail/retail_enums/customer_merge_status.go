package retail_enums

// CustomerMergeStatus is the state of a CustomerMergeOperation that folds a
// source retail customer into a target. pending is recorded and not yet
// fenced; fenced means the source accepts no new orders, carts, points or
// sign-in changes; applying means Customers is calling the peers in order
// (Orders, Pricing, Payments); completed is final and irreversible; failed
// keeps the fence and receipts so the same operation can be retried.
type CustomerMergeStatus string

const (
	CustomerMergeStatusPending   CustomerMergeStatus = "pending"
	CustomerMergeStatusFenced    CustomerMergeStatus = "fenced"
	CustomerMergeStatusApplying  CustomerMergeStatus = "applying"
	CustomerMergeStatusCompleted CustomerMergeStatus = "completed"
	CustomerMergeStatusFailed    CustomerMergeStatus = "failed"
)

// IsValid reports whether s is a known CustomerMergeStatus value.
func (s CustomerMergeStatus) IsValid() bool {
	switch s {
	case CustomerMergeStatusPending, CustomerMergeStatusFenced,
		CustomerMergeStatusApplying, CustomerMergeStatusCompleted,
		CustomerMergeStatusFailed:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s CustomerMergeStatus) String() string { return string(s) }
