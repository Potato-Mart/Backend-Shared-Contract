package retail

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"

// CustomerMergeConflict is a difference between the source and target that
// does not block the merge but that staff should see before confirming, for
// example two different dates of birth or a source email the target lacks.
// Code is an open snake_case key owned by the reporting service; the target's
// value wins unless the service's merge rules say otherwise.
type CustomerMergeConflict struct {
	Service retail_enums.CustomerMergeService `json:"service"`
	Code    string                            `json:"code"`
	Detail  string                            `json:"detail,omitempty"`
}
