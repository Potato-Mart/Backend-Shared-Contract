package message_enums

// AudienceOrderMode selects how a customer message audience filters by order
// history: none applies no rule; count matches customers with more than a
// minimum number of orders in a time range.
type AudienceOrderMode string

const (
	AudienceOrderModeNone  AudienceOrderMode = "none"
	AudienceOrderModeCount AudienceOrderMode = "count"
)

// IsValid reports whether the value is a supported AudienceOrderMode.
func (v AudienceOrderMode) IsValid() bool {
	switch v {
	case AudienceOrderModeNone, AudienceOrderModeCount:
		return true
	}
	return false
}

// String returns the wire value.
func (v AudienceOrderMode) String() string { return string(v) }
