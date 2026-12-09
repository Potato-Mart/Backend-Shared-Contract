package message

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
)

// CustomerMessageOrderRule filters an audience by order history.
//
// Mode none applies no rule, and MinCount, From and To stay empty. Mode count
// matches customers who placed more than MinCount orders at or after From and
// before To. MinCount is 0 to 1000 (0, or absent, means at least one order).
// From and To are required UTC instants with From before To, at most two years
// apart. Orders decides which orders count.
type CustomerMessageOrderRule struct {
	Mode     message_enums.AudienceOrderMode `json:"mode"`
	MinCount int                             `json:"min_count,omitempty"`
	From     *time.Time                      `json:"from,omitempty"`
	To       *time.Time                      `json:"to,omitempty"`
}
