package message

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
)

// CustomerMessageSummary is one customer message as a list row. Every field
// has the meaning of the CustomerMessage field with the same JSON name;
// UpdatedBy is the staff email address of the last change.
type CustomerMessageSummary struct {
	Code           string                                 `json:"code"`
	CountryCode    geography.CountryCode                  `json:"country_code"`
	Title          string                                 `json:"title"`
	Channel        notification_enums.NotificationChannel `json:"channel"`
	Status         message_enums.CustomerMessageStatus    `json:"status"`
	RecipientCount int                                    `json:"recipient_count"`
	UpdatedAt      time.Time                              `json:"updated_at"`
	UpdatedBy      string                                 `json:"updated_by,omitempty"`
	SentAt         *time.Time                             `json:"sent_at,omitempty"`
	ScheduledAt    *time.Time                             `json:"scheduled_at,omitempty"`
	Revision       int64                                  `json:"revision"`

	SourceCampaignCode string `json:"source_campaign_code,omitempty"`
}
