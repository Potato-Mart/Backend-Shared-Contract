package message

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"

// CustomerMessageAudience is the saved rule set that chooses a message's
// recipients. Notification resolves the rules when it counts the audience and
// again when the message is sent, and then drops customers whose consent or
// contact details do not allow the channel.
//
// When Groups is empty, the flat States, Gender, IncludeUnsetGender, Orders,
// CustomerGroups and CustomerListID fields form the single include group, so
// audiences saved before groups existed keep their meaning. When Groups is
// set, the flat fields must hold their zero or any value (no states, gender
// any or empty, no unset-gender flag, order mode none or empty, no customer
// groups, no customer list) and are ignored.
//
// CustomerGroups lists the customer groups Insights puts customers in; empty
// means every customer, in a group or not.
//
// CustomerListID names a stored list of hand-picked customers that
// Notification keeps (see CustomerMessageAudienceGroup.CustomerListID); empty
// applies no list rule.
//
// A customer is included when they match any include group; the rules inside
// one group must all match. A customer who matches any Exclude group is left
// out even when they match an include group: exclusion wins. An audience has
// at most 10 include groups and at most 10 exclude groups; Notification
// enforces the limit.
type CustomerMessageAudience struct {
	States             []string                              `json:"states,omitempty"`
	Gender             message_enums.AudienceGender          `json:"gender"`
	IncludeUnsetGender bool                                  `json:"include_unset_gender"`
	Orders             CustomerMessageOrderRule              `json:"orders"`
	CustomerGroups     []message_enums.AudienceCustomerGroup `json:"customer_groups,omitempty"`
	CustomerListID     string                                `json:"customer_list_id,omitempty"`
	Groups             []CustomerMessageAudienceGroup        `json:"groups,omitempty"`
	Exclude            []CustomerMessageAudienceGroup        `json:"exclude,omitempty"`
}
