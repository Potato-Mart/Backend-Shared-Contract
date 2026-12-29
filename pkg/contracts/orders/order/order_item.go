package order

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/buyer"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/fulfilment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/product"
	supplyfulfilment "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/fulfilment"
)

// OrderItem is the frozen product, package, pricing, and fulfilment state for
// one purchased line.
//
// ProductNames is ProductName by language, captured with it: at most one per
// language, in the product's name order, and never rewritten by a later rename.
// ProductName stays the fallback. See localization.LocalizedName.
type OrderItem struct {
	ID string `json:"id"`
	// SKUCode is the frozen SKU code captured when the line was priced.
	SKUCode              string                                         `json:"sku_code"`
	ProductName          string                                         `json:"product_name"`
	ProductNames         []localization.LocalizedName                   `json:"product_names,omitempty"`
	ProductImage         *security.ObjectMedia                          `json:"product_image,omitempty"`
	ProductPackageOption product.ProductPackageOption                   `json:"product_package_option"`
	CapturedAt           time.Time                                      `json:"captured_at"`
	VariantTitle         string                                         `json:"variant_title,omitempty"`
	Components           []fulfilment.PricedPackageComponent            `json:"components"`
	TotalBaseUnits       int64                                          `json:"total_base_units"`
	Pricing              *buyer.PricingContext                          `json:"pricing,omitempty"`
	SubstitutionPolicy   LooseSubstitutionPolicySnapshot                `json:"substitution_policy"`
	RequestedComposition packaging.PackageCompositionSnapshot           `json:"requested_composition"`
	AllocatedComposition packaging.PackageCompositionSnapshot           `json:"allocated_composition"`
	PackedComposition    packaging.PackageCompositionSnapshot           `json:"packed_composition"`
	ReturnedComposition  packaging.PackageCompositionSnapshot           `json:"returned_composition"`
	RefundedComposition  packaging.PackageCompositionSnapshot           `json:"refunded_composition"`
	Substitutions        []supplyfulfilment.PackageSubstitutionSnapshot `json:"substitutions,omitempty"`
	DiscountAmount       money.Money                                    `json:"discount_amount"`
	Total                money.Money                                    `json:"total"`
	Preorder             *PreorderItemState                             `json:"preorder,omitempty"`
}
