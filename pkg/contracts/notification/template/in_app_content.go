package template

import (
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
)

// InAppContent is the authored content of one in-app inbox item, the in_app
// arm of a LocalizedNotificationContent.
//
// Title and Body are the item's translated copy. ButtonLabel is the optional
// translated label of a button that opens the item's link; it needs a link.
// Without a ButtonLabel, a link opens when the customer taps the item.
//
// Image is an optional banner shown with the item. Target is the typed
// destination the item opens and ActionURL an authored link; at most one of
// them is set. Image, Target and ActionURL are not translatable: every
// language variant carries the same values. Notification owns the limits and
// validation of every field.
type InAppContent struct {
	Title       string                `json:"title"`
	Body        string                `json:"body"`
	ButtonLabel string                `json:"button_label,omitempty"`
	Image       *security.ObjectMedia `json:"image,omitempty"`
	Target      *link.LinkTarget      `json:"target,omitempty"`
	ActionURL   string                `json:"action_url,omitempty"`
}
