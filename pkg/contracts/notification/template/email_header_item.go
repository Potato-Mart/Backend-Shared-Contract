package template

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
)

// EmailHeaderItem is one item of a header_bar email block. ID is stable and
// unique within the block (1 to 40 lowercase letters, digits or hyphens).
// Label is the visible text, at most 80 characters, and the only field that
// is translated; it carries no [words]{n} markers. Target is where a link or
// button item goes; a text item has none. BackgroundColor (#RRGGBB) fills a
// button item and applies to button items only. NewLine starts a new line of
// the header bar with this item, in every language; it changes nothing on the
// first item.
type EmailHeaderItem struct {
	ID              string                             `json:"id"`
	Kind            template_enums.EmailHeaderItemKind `json:"kind"`
	Label           string                             `json:"label"`
	Target          *link.LinkTarget                   `json:"target,omitempty"`
	Style           *EmailTextStyle                    `json:"style,omitempty"`
	BackgroundColor string                             `json:"background_color,omitempty"`
	NewLine         bool                               `json:"new_line,omitempty"`
}
