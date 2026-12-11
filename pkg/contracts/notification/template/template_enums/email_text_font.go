package template_enums

// EmailTextFont names the font of styled email text. Notification maps each to
// a stack of fonts that mail apps already have; no font is downloaded.
type EmailTextFont string

const (
	EmailTextFontArial     EmailTextFont = "arial"
	EmailTextFontGeorgia   EmailTextFont = "georgia"
	EmailTextFontVerdana   EmailTextFont = "verdana"
	EmailTextFontTrebuchet EmailTextFont = "trebuchet"
	EmailTextFontCourier   EmailTextFont = "courier"
)

// IsValid reports whether the value is a supported EmailTextFont.
func (v EmailTextFont) IsValid() bool {
	switch v {
	case EmailTextFontArial, EmailTextFontGeorgia, EmailTextFontVerdana, EmailTextFontTrebuchet, EmailTextFontCourier:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailTextFont) String() string { return string(v) }
