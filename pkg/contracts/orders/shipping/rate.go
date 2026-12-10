package shipping

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping/shipping_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification/classification_enums"
)

// Rate is one shipping rate of a zone. Cost is the optional carrier cost of
// the rate, excluding GST and in Price's currency; it is staff-only and is
// omitted from every checkout, storefront and other public projection.
type Rate struct {
	ID            string                           `json:"id"`
	ZoneID        string                           `json:"zone_id"`
	Name          shipping_enums.ShippingRateName  `json:"name"`
	Price         money.Money                      `json:"price"`
	FreeAbove     *money.Money                     `json:"free_above,omitempty"`
	EstimatedDays string                           `json:"estimated_days,omitempty"`
	StorageType   classification_enums.StorageType `json:"storage_type,omitempty"`
	PackageLimits *PackageLimits                   `json:"package_limits,omitempty"`
	IsActive      bool                             `json:"is_active"`
	Cost          *RateCost                        `json:"cost,omitempty"`

	audit.AuditFields
}
