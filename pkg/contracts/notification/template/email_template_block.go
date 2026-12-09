package template

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
)

// EmailTemplateBlock has a stable document-unique ID and a kind-specific payload:
// heading: Text and Level (1..3); paragraph: Text and optional Links; button:
// Text and exactly one of ActionURL or Target; image: Media, AltText (explicit
// empty alt is decorative) and optional Target, which makes the image a link;
// divider: no payload; system_section: SectionCode only; products: Products
// only. Style is an optional presentation value for editable blocks;
// protected system sections use server-owned style. Notification rejects
// irrelevant fields and preserves nontext values across translations.
// SectionCode is an open owner-managed identifier with no runtime payload;
// Notification owns required placement/count and protected rendering.
//
// Paragraph links: Text may mark linked words as [words]{n}, where n is an
// integer from 1 to 20 that names the entry in Links with the same ID. Every
// marker ID has exactly one link, every link is used by at least one marker,
// and markers do not nest or contain another marker's brackets. Translations
// translate the words inside the brackets and keep every marker ID; Links
// (and every other nontext value) are identical in every language variant.
//
// Authored customer messages link with Target. Templates keep ActionURL on
// buttons, and ActionURL keeps its existing meaning.
type EmailTemplateBlock struct {
	ID          string                                `json:"id"`
	Kind        template_enums.EmailTemplateBlockKind `json:"kind"`
	Text        *string                               `json:"text,omitempty"`
	Level       *int                                  `json:"level,omitempty"`
	ActionURL   string                                `json:"action_url,omitempty"`
	Target      *link.LinkTarget                      `json:"target,omitempty"`
	Links       []EmailTextLink                       `json:"links,omitempty"`
	Media       *security.ObjectMedia                 `json:"media,omitempty"`
	AltText     *string                               `json:"alt_text,omitempty"`
	SectionCode string                                `json:"section_code,omitempty"`
	Products    *EmailProductsBlock                   `json:"products,omitempty"`
	Style       *EmailBlockStyle                      `json:"style,omitempty"`
}
