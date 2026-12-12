package message

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"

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
//
// CustomerGroups lists the customer groups Insights puts customers in, each
// at most once; empty means every customer, in a group or not. Otherwise the
// customer must be in one of them, so a customer who has never ordered does
// not match.
//
// CustomerListID names a customer list Notification stores: customer numbers
// staff pasted or uploaded, kept by Notification under an opaque id in the
// message's country. Empty applies no list rule; otherwise the customer must
// be on that list, on top of the group's other rules. In an exclude group it
// leaves the listed customers out. A list member is still an ACTIVE retail
// customer in the message's country and markets, and is still dropped when
// their consent or contact details do not allow the channel, like any other
// audience member.
type CustomerMessageAudienceGroup struct {
	States             []string                              `json:"states,omitempty"`
	Gender             message_enums.AudienceGender          `json:"gender"`
	IncludeUnsetGender bool                                  `json:"include_unset_gender"`
	Orders             CustomerMessageOrderRule              `json:"orders"`
	CustomerGroups     []message_enums.AudienceCustomerGroup `json:"customer_groups,omitempty"`
	CustomerListID     string                                `json:"customer_list_id,omitempty"`
}
