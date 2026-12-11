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
// only; social_links: SocialLinks only; image_text: see below; header_bar:
// Header only. Style is an optional presentation value for editable blocks;
// protected system sections use server-owned style. Notification rejects
// irrelevant fields and preserves nontext values across translations.
// SectionCode is an open owner-managed identifier with no runtime payload;
// Notification owns required placement/count and protected rendering.
//
// Word markers: Text may mark words as [words]{n}, where n is an integer from
// 1 to 60 that names the entry with the same ID in Links (where the words
// go), in TextMarks (how they look), or in both. Every marker ID has at least
// one of the two, every entry is used by at least one marker, and markers do
// not nest or contain another marker's brackets: bold words inside a link are
// separate markers side by side, each with its own ID and its own copy of the
// target. Links apply to paragraph and image_text text; TextMarks apply to
// the Text of heading, paragraph, button and image_text blocks. Translations
// translate the words inside the brackets and keep every marker ID; Links,
// TextMarks (and every other nontext value) are identical in every language
// variant.
//
// Authored customer messages link with Target. Templates keep ActionURL on
// buttons, and ActionURL keeps its existing meaning.
//
// social_links: SocialLinks lists 1 to 8 EmailSocialLink entries, drawn as one
// row of icons in that order, each platform at most once. The links are
// identical in every language variant.
//
// image_text: an image beside text. Media and AltText describe the image as
// on an image block. Heading is the optional heading text and Text the body
// text, which may carry Links markers as on a paragraph. An optional button
// is ButtonText with Target (ButtonText requires Target); a Target also
// makes the image a link. ImagePosition is left (also when absent) or right;
// both stay side by side on narrow screens. Heading, Text, ButtonText and
// AltText are translatable; Media, Target, Links and ImagePosition are
// identical in every language variant.
//
// header_bar: Header is a row of text, links and buttons. Each item's Label
// is translatable; everything else in Header is identical in every language
// variant.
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

	SocialLinks   []EmailSocialLink                 `json:"social_links,omitempty"`
	Heading       *string                           `json:"heading,omitempty"`
	ButtonText    *string                           `json:"button_text,omitempty"`
	ImagePosition template_enums.EmailImagePosition `json:"image_position,omitempty"`

	TextMarks []EmailTextMark `json:"text_marks,omitempty"`
	Header    *EmailHeaderBar `json:"header,omitempty"`
}
