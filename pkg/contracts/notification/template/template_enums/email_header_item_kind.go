package template_enums

// EmailHeaderItemKind identifies what one item of a header_bar email block is:
// plain text, a linked label or a button.
type EmailHeaderItemKind string

const (
	EmailHeaderItemKindText   EmailHeaderItemKind = "text"
	EmailHeaderItemKindLink   EmailHeaderItemKind = "link"
	EmailHeaderItemKindButton EmailHeaderItemKind = "button"
)

// IsValid reports whether the value is a supported EmailHeaderItemKind.
func (v EmailHeaderItemKind) IsValid() bool {
	switch v {
	case EmailHeaderItemKindText, EmailHeaderItemKindLink, EmailHeaderItemKindButton:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailHeaderItemKind) String() string { return string(v) }
