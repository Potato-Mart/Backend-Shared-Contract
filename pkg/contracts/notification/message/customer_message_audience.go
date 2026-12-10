package message

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"

// CustomerMessageAudience is the saved rule set that chooses a message's
// recipients. Notification resolves the rules when it counts the audience and
// again when the message is sent, and then drops customers whose consent or
// contact details do not allow the channel.
//
// When Groups is empty, the flat States, Gender, IncludeUnsetGender and Orders
// fields form the single include group, so audiences saved before groups
// existed keep their meaning. When Groups is set, the flat fields must hold
// their zero or any value (no states, gender any or empty, no unset-gender
// flag, order mode none or empty) and are ignored.
//
// A customer is included when they match any include group; the rules inside
// one group must all match. A customer who matches any Exclude group is left
// out even when they match an include group: exclusion wins. An audience has
// at most 10 include groups and at most 10 exclude groups; Notification
// enforces the limit.
type CustomerMessageAudience struct {
	States             []string                       `json:"states,omitempty"`
	Gender             message_enums.AudienceGender   `json:"gender"`
	IncludeUnsetGender bool                           `json:"include_unset_gender"`
	Orders             CustomerMessageOrderRule       `json:"orders"`
	Groups             []CustomerMessageAudienceGroup `json:"groups,omitempty"`
	Exclude            []CustomerMessageAudienceGroup `json:"exclude,omitempty"`
}

// CustomerMessageAudienceGroup is one include or exclude group of a customer
// message audience. A customer matches the group when they match every rule
// in it.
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
type CustomerMessageAudienceGroup struct {
	States             []string                     `json:"states,omitempty"`
	Gender             message_enums.AudienceGender `json:"gender"`
	IncludeUnsetGender bool                         `json:"include_unset_gender"`
	Orders             CustomerMessageOrderRule     `json:"orders"`
}
