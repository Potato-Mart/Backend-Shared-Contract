package push

import (
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
)

// PushNotification is the provider-neutral authored content for one push
// notification delivery.
//
// Target is the typed destination the notification opens. Authored customer
// messages use Target and leave ActionURL and Image empty; templates keep
// ActionURL and Image. A push target never has kind web. Target, ActionURL
// and Image are not translatable: every language variant carries the same
// values.
type PushNotification struct {
	Title     string                `json:"title"`
	Body      string                `json:"body"`
	ActionURL string                `json:"action_url,omitempty"`
	Image     *security.ObjectMedia `json:"image,omitempty"`
	Target    *link.LinkTarget      `json:"target,omitempty"`
}
