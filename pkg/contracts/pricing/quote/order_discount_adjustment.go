package quote

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/quote/quote_enums"
)

// OrderDiscountAdjustment is the Pricing-owned evidence of one staff discount
// adjustment added to an existing order by an edit. It is separate from the
// order's create-time special discount (CartManualDiscountEvidence), which an
// edit never replaces or removes. Every edit that includes an adjustment adds
// one new entry; earlier entries stay as fixed signed amounts.
//
// Pricing values the adjustment on the eligible products total after
// promotions, the coupon, the special discount and every earlier adjustment;
// delivery is never part of it. A positive amount takes money off and a
// negative amount adds money back. Pricing allocates AppliedAmount and
// AppliedTax onto the line snapshots (PriceSnapshot.DiscountAdjustments) and
// transaction owners freeze this evidence without re-deriving it.
//
// Exactly one requested value is present for Mode: PercentBasisPoints for
// percent (signed; 10000 is 100%), RequestedAmount for amount (signed), and
// TargetTotal for set_total (the new eligible products total, never
// negative). All amounts are gross, tax-inclusive merchandise values.
type OrderDiscountAdjustment struct {
	// ID is the order edit (amendment) id that added the adjustment. A legacy
	// entry uses the id of the edit that recorded the original discount.
	ID                 string                         `json:"id"`
	Mode               quote_enums.ManualDiscountMode `json:"mode"`
	PercentBasisPoints *int64                         `json:"percent_basis_points,omitempty"`
	RequestedAmount    *money.Money                   `json:"requested_amount,omitempty"`
	TargetTotal        *money.Money                   `json:"target_total,omitempty"`
	// BaseTotal is the eligible products total just before this adjustment.
	BaseTotal money.Money `json:"base_total"`
	// AppliedAmount is the signed gross amount currently applied (positive
	// took off, negative added back) and AppliedTax its signed tax part. They
	// equal the sums of the line allocations, so they shrink when lines that
	// carried a share are removed by a later edit.
	AppliedAmount money.Money `json:"applied_amount"`
	AppliedTax    money.Money `json:"applied_tax"`
	// ReasonCode is an optional, service-validated category; Reason is the
	// staff explanation. ActorUserID is the staff member who added it.
	ReasonCode  string    `json:"reason_code,omitempty"`
	Reason      string    `json:"reason,omitempty"`
	ActorUserID string    `json:"actor_user_id,omitempty"`
	AppliedAt   time.Time `json:"applied_at"`
	// Legacy marks an entry converted from an administrative discount
	// recorded before adjustments existed; its amount is unchanged.
	Legacy bool `json:"legacy,omitempty"`
}
