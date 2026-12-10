package template_enums

// EmailImagePosition places the image of an image_text email block beside its
// text. An absent value means left. Narrow screens stack the image above the
// text whatever the position.
type EmailImagePosition string

const (
	EmailImagePositionLeft  EmailImagePosition = "left"
	EmailImagePositionRight EmailImagePosition = "right"
)

// IsValid reports whether the value is a supported EmailImagePosition.
func (v EmailImagePosition) IsValid() bool {
	switch v {
	case EmailImagePositionLeft, EmailImagePositionRight:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailImagePosition) String() string { return string(v) }
