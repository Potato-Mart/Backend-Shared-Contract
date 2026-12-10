package retail

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"

// CustomerMergePeerPreview is one service's dry-run answer for a customer
// merge. Refusals is empty when the service can merge. Counts holds what the
// service would move from the source to the target under open snake_case keys
// such as orders, points_balance, gift_cards, coupons or addresses; a missing
// key means zero.
type CustomerMergePeerPreview struct {
	Service   retail_enums.CustomerMergeService `json:"service"`
	Refusals  []CustomerMergeRefusal            `json:"refusals,omitempty"`
	Counts    map[string]int64                  `json:"counts,omitempty"`
	Conflicts []CustomerMergeConflict           `json:"conflicts,omitempty"`
}
