package notification

import (
	"time"
)

// MessageEngagementFact is Notification's immutable analytical fact for one
// recipient's engagement with a customer message
// (analytics.message_engagement_fact on notification-events). MessageCode,
// RunID, RecipientKey and Channel mean the same as on MessageDeliveryFact.
//
// Kind is one of:
//   - open: the recipient opened the email or the push notification;
//   - click: the recipient followed a link in the message;
//   - unsubscribe: the recipient unsubscribed through the message.
//
// For a click, BlockID and BlockType name the email block that held the link,
// LinkIndex is its 1-based position among that block's links, and TargetHost
// is the host name of the destination, never the full URL. They are empty for
// other kinds.
//
// BotSuspected marks a machine open or click, such as a mail privacy prefetch
// or a link scanner; consumers count those separately from human engagement.
// UserAgentClass is a coarse client class (for example mail_proxy, scanner,
// desktop, mobile), never the raw user agent.
//
// RecipientKey is an HMAC of Notification's recipient row id. It is
// pseudonymous and never a customer number, email address or user id. The
// same FactID always carries the same content.
type MessageEngagementFact struct {
	FactID         string    `json:"fact_id"`
	CountryCode    string    `json:"country_code"`
	MessageCode    string    `json:"message_code"`
	RunID          string    `json:"run_id"`
	RecipientKey   string    `json:"recipient_key"`
	Channel        string    `json:"channel"`
	Kind           string    `json:"kind"`
	BlockID        string    `json:"block_id,omitempty"`
	BlockType      string    `json:"block_type,omitempty"`
	LinkIndex      int       `json:"link_index,omitempty"`
	TargetHost     string    `json:"target_host,omitempty"`
	BotSuspected   bool      `json:"bot_suspected"`
	UserAgentClass string    `json:"user_agent_class,omitempty"`
	FactOccurredAt time.Time `json:"fact_occurred_at"`
}
