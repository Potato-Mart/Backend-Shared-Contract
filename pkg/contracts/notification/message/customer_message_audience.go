package message

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"

// CustomerMessageAudience is the saved rule set that chooses a message's
// recipients. A customer must match every rule. Notification resolves the
// rules when it counts the audience and again when the message is sent, and
// then drops customers whose consent or contact details do not allow the
// channel.
//
// States lists Australian state and territory codes (NSW, VIC, QLD, WA, SA,
// TAS, ACT, NT), each at most once; empty means every state. A customer's
// state is the one Customers records for them.
//
// Gender any matches every customer and ignores IncludeUnsetGender. Any other
// value matches customers with that gender, plus customers with no recorded
// gender when IncludeUnsetGender is true.
//
// Orders filters by order history; mode none applies no order rule.
type CustomerMessageAudience struct {
	States             []string                     `json:"states,omitempty"`
	Gender             message_enums.AudienceGender `json:"gender"`
	IncludeUnsetGender bool                         `json:"include_unset_gender"`
	Orders             CustomerMessageOrderRule     `json:"orders"`
}
