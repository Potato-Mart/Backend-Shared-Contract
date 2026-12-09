package message_enums

// CustomerMessageRunKind tells a customer message's first send from a resend.
type CustomerMessageRunKind string

const (
	CustomerMessageRunKindSend   CustomerMessageRunKind = "send"
	CustomerMessageRunKindResend CustomerMessageRunKind = "resend"
)

// IsValid reports whether the value is a supported CustomerMessageRunKind.
func (v CustomerMessageRunKind) IsValid() bool {
	switch v {
	case CustomerMessageRunKindSend, CustomerMessageRunKindResend:
		return true
	}
	return false
}

// String returns the wire value.
func (v CustomerMessageRunKind) String() string { return string(v) }
