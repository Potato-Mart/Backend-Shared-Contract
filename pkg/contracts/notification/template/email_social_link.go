package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"

// EmailSocialLink is one icon link of a social_links email block: Platform
// picks the icon and URL is the absolute https address it opens. A block
// names each platform at most once. Links are not translated and are
// identical in every language variant.
type EmailSocialLink struct {
	Platform template_enums.EmailSocialPlatform `json:"platform"`
	URL      string                             `json:"url"`
}
