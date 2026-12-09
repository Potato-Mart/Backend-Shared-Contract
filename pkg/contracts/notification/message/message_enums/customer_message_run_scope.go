package message_enums

// CustomerMessageRunScope names who a delivery run covers: all recipients, or
// only those whose latest outcome failed. A resend request names one of these.
type CustomerMessageRunScope string

const (
	CustomerMessageRunScopeAll    CustomerMessageRunScope = "all"
	CustomerMessageRunScopeFailed CustomerMessageRunScope = "failed"
)

// IsValid reports whether the value is a supported CustomerMessageRunScope.
func (v CustomerMessageRunScope) IsValid() bool {
	switch v {
	case CustomerMessageRunScopeAll, CustomerMessageRunScopeFailed:
		return true
	}
	return false
}

// String returns the wire value.
func (v CustomerMessageRunScope) String() string { return string(v) }
