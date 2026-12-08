package warehouse

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse/warehouse_enums"
)

// StockCountRequestRecord is a stock count request: a count of one stock
// location that staff submit for office approval instead of applying it at
// once. Number is the human
// reference ("CR-…"). Mode is the location's count mode, as for a direct
// location count: EACH, CASE or MIXED. ReasonCode uses the same codes as a
// direct location count. SnapshotToken is the location count snapshot the
// count was taken against.
//
// Approval applies each line's found difference (counted minus expected) to
// current stock and records the per-line result; rejection and cancellation
// apply nothing. DecidedBy, DecidedAt and DecisionReason are set when the
// request leaves PENDING. Supply owns numbering, validation, permissions and
// the approval rules.
type StockCountRequestRecord struct {
	ID             string                                  `json:"id"`
	Number         string                                  `json:"number"`
	DepotCode      string                                  `json:"depot_code"`
	LocationCode   string                                  `json:"location_code"`
	MarketCode     string                                  `json:"market_code,omitempty"`
	Mode           string                                  `json:"mode"`
	Status         warehouse_enums.StockCountRequestStatus `json:"status"`
	ReasonCode     string                                  `json:"reason_code"`
	Note           string                                  `json:"note,omitempty"`
	RequestedBy    string                                  `json:"requested_by"`
	RequestedAt    time.Time                               `json:"requested_at"`
	DecidedBy      string                                  `json:"decided_by,omitempty"`
	DecidedAt      *time.Time                              `json:"decided_at,omitempty"`
	DecisionReason string                                  `json:"decision_reason,omitempty"`
	SnapshotToken  string                                  `json:"snapshot_token"`
	Lines          []StockCountRequestLine                 `json:"lines"`
	Revision       int64                                   `json:"revision"`
	CreatedAt      time.Time                               `json:"created_at"`
	UpdatedAt      time.Time                               `json:"updated_at"`
}
