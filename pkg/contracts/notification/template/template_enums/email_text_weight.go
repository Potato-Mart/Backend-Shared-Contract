package template_enums

// EmailTextWeight is the thickness of styled email text.
type EmailTextWeight string

const (
	EmailTextWeightThin    EmailTextWeight = "thin"
	EmailTextWeightRegular EmailTextWeight = "regular"
	EmailTextWeightBold    EmailTextWeight = "bold"
)

// IsValid reports whether the value is a supported EmailTextWeight.
func (v EmailTextWeight) IsValid() bool {
	switch v {
	case EmailTextWeightThin, EmailTextWeightRegular, EmailTextWeightBold:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailTextWeight) String() string { return string(v) }
