package message_enums

// AudienceOrderMode selects how a customer message audience filters by order
// history: none applies no rule; count matches customers with more than a
// minimum number of orders in a time range; at_most matches customers with at
// most that many orders in the range, including none; never matches customers
// with no orders in the range.
type AudienceOrderMode string

const (
	AudienceOrderModeNone  AudienceOrderMode = "none"
	AudienceOrderModeCount AudienceOrderMode = "count"
	// AudienceOrderModeAtMost matches customers who placed at most MinCount
	// orders in [From, To), including customers who placed none.
	AudienceOrderModeAtMost AudienceOrderMode = "at_most"
	// AudienceOrderModeNever matches customers who placed no orders in
	// [From, To); MinCount stays empty.
	AudienceOrderModeNever AudienceOrderMode = "never"
)

// IsValid reports whether the value is a supported AudienceOrderMode.
func (v AudienceOrderMode) IsValid() bool {
	switch v {
	case AudienceOrderModeNone, AudienceOrderModeCount, AudienceOrderModeAtMost, AudienceOrderModeNever:
		return true
	}
	return false
}

// String returns the wire value.
func (v AudienceOrderMode) String() string { return string(v) }
