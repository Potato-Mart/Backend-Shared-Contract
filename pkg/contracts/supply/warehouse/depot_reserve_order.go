package warehouse

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"

// DepotReserveOrder is a shop depot's staff-set order of depots that
// reservations draw from, one list per package form. Each list names the shop
// itself and its supporting depots, first choice first; for example a shop A7
// supported by D3 may take CASE lines from D3 first (Case: ["D3", "A7"]) and
// EACH lines from itself first (Each: ["A7", "D3"]). An empty list keeps
// Supply's default order (the shop, then its supports by link priority).
// Supply owns validation: a list holds the shop and only depots that support
// it, each once.
type DepotReserveOrder struct {
	ShopDepotCode string   `json:"shop_depot_code"`
	Case          []string `json:"case,omitempty"`
	Each          []string `json:"each,omitempty"`
	Revision      int64    `json:"revision"`

	audit.AuditFields
}
