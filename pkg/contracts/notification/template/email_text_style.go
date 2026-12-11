package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"

// EmailTextStyle is how email text looks. Every field is optional: an absent
// field keeps what the text would have without it (a word keeps its block's
// text style, a block keeps its kind's default and then the theme).
//
// FontSize is in pixels, 10 to 48; 0 (absent) means not set. Color is the
// text colour and Highlight the colour behind the letters, both #RRGGBB (six
// hex digits, either case). Italic and Underline are pointers so that a word
// can switch off what its block switches on. A style is presentation only and
// is identical in every language variant.
type EmailTextStyle struct {
	FontFamily template_enums.EmailTextFont   `json:"font_family,omitempty"`
	FontSize   int                            `json:"font_size,omitempty"`
	Weight     template_enums.EmailTextWeight `json:"weight,omitempty"`
	Italic     *bool                          `json:"italic,omitempty"`
	Underline  *bool                          `json:"underline,omitempty"`
	Color      string                         `json:"color,omitempty"`
	Highlight  string                         `json:"highlight,omitempty"`
}
