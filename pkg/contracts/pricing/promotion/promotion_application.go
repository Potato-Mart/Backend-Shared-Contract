package promotion

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
)

// PromotionApplication is the immutable result of applying one promotion
// relation to products in a sale order. It retains resolved inputs and
// customer-approved copy without embedding the mutable Promotion definition.
//
// Every list is left out of the JSON when it is empty, so a reader treats an
// absent list as empty and never as an error. PromotionID, PromotionKind,
// PromotionRevision, RelationID and AppliedAt are always present, but producers
// do not guarantee a positive revision or a non-empty relation id: a reader
// that only displays an application accepts 0 and "".
type PromotionApplication struct {
	PromotionID       string `json:"promotion_id"`
	PromotionKind     string `json:"promotion_kind"`
	PromotionRevision int64  `json:"promotion_revision"`
	RelationID        string `json:"relation_id"`

	// ResolvedQualifierSKUCodes is absent when the mechanic has no separate
	// qualifying products, for example a plain product discount.
	// ResolvedTargetSKUCodes, ResolvedTerms and ResolvedAmounts are absent when
	// the producer recorded none; that never means a zero discount.
	ResolvedQualifierSKUCodes []string          `json:"resolved_qualifier_sku_codes,omitempty"`
	ResolvedTargetSKUCodes    []string          `json:"resolved_target_sku_codes,omitempty"`
	ResolvedTerms             []PromotionTerm   `json:"resolved_terms,omitempty"`
	ResolvedAmounts           []PromotionAmount `json:"resolved_amounts,omitempty"`
	// ResolvedTargetPackageAllocations identifies the purchased packages that
	// received this application. Pricing bounds AppliedPackageCount against the
	// matching order item's immutable requested package count and the remaining
	// fully paid eligible quantity, never base units or later picked/packed
	// substitutions. Absent means the mechanic recorded no per-package
	// allocation (buy-one-get-one, add-on and bundle applications can omit it),
	// not that no package was discounted.
	ResolvedTargetPackageAllocations []PromotionTargetPackageAllocation `json:"resolved_target_package_allocations,omitempty"`
	// Names, DisplayMessages and ReceiptMessages repeat approved promotion copy
	// and are each omitted when it has none.
	Names           []localization.LocalizedName `json:"names,omitempty"`
	DisplayMessages []localization.LocalizedText `json:"display_messages,omitempty"`
	ReceiptMessages []localization.LocalizedText `json:"receipt_messages,omitempty"`
	AppliedAt       time.Time                    `json:"applied_at"`
}
