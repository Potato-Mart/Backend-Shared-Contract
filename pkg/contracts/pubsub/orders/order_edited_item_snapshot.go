package orders

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging"
)

// OrderEditedItemSnapshot is the customer-safe requested package composition
// of one order line before or after a committed product edit. It excludes
// payment details and mutable picked, packed or substituted composition.
//
// ProductNames is ProductName by language, captured with it: at most one per
// language, in the product's name order, and never rewritten by a later rename.
// ProductName stays the fallback. See localization.LocalizedName.
type OrderEditedItemSnapshot struct {
	OrderItemID          string                               `json:"order_item_id"`
	SKUCode              string                               `json:"sku_code"`
	ProductName          string                               `json:"product_name"`
	ProductNames         []localization.LocalizedName         `json:"product_names,omitempty"`
	PackageOption        packaging.PackageOptionRef           `json:"package_option"`
	RequestedComposition packaging.PackageCompositionSnapshot `json:"requested_composition"`
}
