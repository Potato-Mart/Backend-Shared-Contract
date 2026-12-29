package fulfilment

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging"
)

// PackingLine carries package compositions through fulfilment and returns.
//
// ProductNames is ProductName by language, captured with it: at most one per
// language, in the product's name order, and never rewritten by a later rename.
// ProductName stays the fallback. See localization.LocalizedName.
type PackingLine struct {
	ID                     string                               `json:"id"`
	OrderItemID            string                               `json:"order_item_id"`
	SKUCode                string                               `json:"sku_code"`
	ProductName            string                               `json:"product_name,omitempty"`
	ProductNames           []localization.LocalizedName         `json:"product_names,omitempty"`
	RequestedComposition   packaging.PackageCompositionSnapshot `json:"requested_composition"`
	AllocatedComposition   packaging.PackageCompositionSnapshot `json:"allocated_composition"`
	PackedComposition      packaging.PackageCompositionSnapshot `json:"packed_composition"`
	SubstitutedComposition packaging.PackageCompositionSnapshot `json:"substituted_composition"`
	ReturnedComposition    packaging.PackageCompositionSnapshot `json:"returned_composition"`
	RefundedComposition    packaging.PackageCompositionSnapshot `json:"refunded_composition"`
	Substitutions          []PackageSubstitutionSnapshot        `json:"substitutions,omitempty"`
}
