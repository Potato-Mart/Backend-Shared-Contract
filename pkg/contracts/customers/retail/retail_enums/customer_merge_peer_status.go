package retail_enums

// CustomerMergePeerStatus is one service's progress on a customer merge.
// applied is idempotent per merge operation ID: a repeated apply returns the
// stored receipt.
type CustomerMergePeerStatus string

const (
	CustomerMergePeerStatusPending CustomerMergePeerStatus = "pending"
	CustomerMergePeerStatusApplied CustomerMergePeerStatus = "applied"
	CustomerMergePeerStatusFailed  CustomerMergePeerStatus = "failed"
)

// IsValid reports whether s is a known CustomerMergePeerStatus value.
func (s CustomerMergePeerStatus) IsValid() bool {
	switch s {
	case CustomerMergePeerStatusPending, CustomerMergePeerStatusApplied,
		CustomerMergePeerStatusFailed:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s CustomerMergePeerStatus) String() string { return string(s) }
