package retail

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"

// CustomerMergeRefusal is one reason a service will not merge two retail
// customers. Reason is the stable code a client branches on; Detail is an
// optional plain-language note for staff and never carries contact details.
type CustomerMergeRefusal struct {
	Service retail_enums.CustomerMergeService       `json:"service"`
	Reason  retail_enums.CustomerMergeRefusalReason `json:"reason"`
	Detail  string                                  `json:"detail,omitempty"`
}
