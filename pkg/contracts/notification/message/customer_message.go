package message

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template"
)

// CustomerMessage is one staff-authored customer message.
//
// Code is the message's immutable business key within CountryCode. Title is
// the staff-facing name shown in lists and history, never sent to customers;
// it is required and 1 to 120 characters after trimming. Channel is the
// message's first channel and equals Content.Channel. TopicCode is the open
// Notification topic the message is sent under, which decides consent.
// Content holds the first channel's en, zh-TW and zh-CN variants.
//
// Channels lists every channel the message is sent on, each once and in
// order; the first is the primary channel and equals Channel. ChannelContents
// holds one content per channel, in the same order, each with its own
// Channel; its first entry equals Content. Channels are push, in_app (the
// customer's in-app inbox), email and sms; Notification owns which
// combinations a topic allows. Messages saved before v53.94.0 omit Channels
// and ChannelContents and are sent on Channel only.
//
// Audience is saved as rules and resolved again when the message is sent.
// RecipientCount is the number of customers the audience resolved to when the
// message was sent; before that it is the latest estimate, and 0 when the
// audience has not been counted. ScheduledAt is the UTC instant a scheduled
// message starts sending; it is set only while Status is scheduled, and kept
// afterwards as the time the send was scheduled for. SentAt is when the first
// send run started. Delivery is present once a send run has started.
//
// SourceCampaignCode is the Customers campaign code the message was drafted
// from, when staff started it from a campaign; it is empty otherwise and does
// not change who receives the message.
//
// Revision increases on every saved change and guards concurrent edits.
// AuditFields.UpdatedBy and CreatedBy are staff email addresses.
type CustomerMessage struct {
	Code           string                                 `json:"code"`
	CountryCode    geography.CountryCode                  `json:"country_code"`
	Title          string                                 `json:"title"`
	Channel        notification_enums.NotificationChannel `json:"channel"`
	TopicCode      string                                 `json:"topic_code,omitempty"`
	Audience       CustomerMessageAudience                `json:"audience"`
	Content        template.NotificationContent           `json:"content"`
	Status         message_enums.CustomerMessageStatus    `json:"status"`
	ScheduledAt    *time.Time                             `json:"scheduled_at,omitempty"`
	RecipientCount int                                    `json:"recipient_count"`
	SentAt         *time.Time                             `json:"sent_at,omitempty"`
	Delivery       *CustomerMessageDeliverySummary        `json:"delivery,omitempty"`
	Revision       int64                                  `json:"revision"`

	SourceCampaignCode string `json:"source_campaign_code,omitempty"`

	Channels        []notification_enums.NotificationChannel `json:"channels,omitempty"`
	ChannelContents []template.NotificationContent           `json:"channel_contents,omitempty"`

	audit.AuditFields
}
