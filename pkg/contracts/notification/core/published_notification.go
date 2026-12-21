package core

import (
	"time"

	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"
)

// PublishedNotification is the customer-safe in-app inbox projection. It
// deliberately excludes recipient identities, endpoint destinations, provider
// data, delivery attempts/failures, and every non-in-app content arm.
//
// ActionURL is where the item opens: a storefront path or, since v53.94.0, an
// absolute https URL on any topic. Image is an optional banner. ButtonLabel
// is the optional label of a button that opens ActionURL; without it, tapping
// the item opens ActionURL. ButtonLabel is in the customer's language.
type PublishedNotification struct {
	ID          string                                     `json:"id"`
	TopicCode   string                                     `json:"topic_code"`
	Title       string                                     `json:"title"`
	Body        string                                     `json:"body"`
	ActionURL   string                                     `json:"action_url,omitempty"`
	Image       *security.ObjectMedia                      `json:"image,omitempty"`
	ButtonLabel string                                     `json:"button_label,omitempty"`
	Status      notification_enums.InAppNotificationStatus `json:"status"`
	CreatedAt   time.Time                                  `json:"created_at"`
	ReadAt      *time.Time                                 `json:"read_at,omitempty"`
	DismissedAt *time.Time                                 `json:"dismissed_at,omitempty"`
	ExpiresAt   *time.Time                                 `json:"expires_at,omitempty"`
}
