package message

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"

// CustomerMessageChannelCounts is one channel's share of a customer message's
// delivery counts. The counters have the meaning of
// CustomerMessageDeliveryCounts, limited to deliveries on Channel: Skipped
// counts audience members not sent to on this channel, such as customers
// without consent for it or without a usable contact for it.
type CustomerMessageChannelCounts struct {
	Channel notification_enums.NotificationChannel `json:"channel"`

	CustomerMessageDeliveryCounts
}
