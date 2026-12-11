package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"

// EmailBlockStyle is a bounded block presentation override. Omitted tokens
// inherit the enclosing email theme/renderer defaults. All locales retain the
// same style for a given block ID; a translator cannot change it.
//
// BackgroundColor and TextColor are #RRGGBB hex colours (six hex digits,
// either case) and are valid on button blocks only; they override the theme's
// button colours for that one button.
//
// Text is the text style of the whole block: the text of a heading,
// paragraph, button or image_text block, and the default of every item of a
// header_bar block. On a button, TextColor wins over Text.Color. SectionColor
// (#RRGGBB) is the background behind the block, edge to edge of the email's
// content area, and is valid on every editable block kind.
type EmailBlockStyle struct {
	Alignment       template_enums.EmailAlignment `json:"alignment,omitempty"`
	Spacing         template_enums.EmailSpacing   `json:"spacing,omitempty"`
	BackgroundColor string                        `json:"background_color,omitempty"`
	TextColor       string                        `json:"text_color,omitempty"`
	Text            *EmailTextStyle               `json:"text,omitempty"`
	SectionColor    string                        `json:"section_color,omitempty"`
}
