package message_enums

// AudienceGender is the gender rule of a customer message audience. Any
// matches every customer.
type AudienceGender string

const (
	AudienceGenderAny       AudienceGender = "any"
	AudienceGenderFemale    AudienceGender = "female"
	AudienceGenderMale      AudienceGender = "male"
	AudienceGenderNonBinary AudienceGender = "non_binary"
)

// IsValid reports whether the value is a supported AudienceGender.
func (v AudienceGender) IsValid() bool {
	switch v {
	case AudienceGenderAny, AudienceGenderFemale, AudienceGenderMale, AudienceGenderNonBinary:
		return true
	}
	return false
}

// String returns the wire value.
func (v AudienceGender) String() string { return string(v) }
