package product

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification"
)

// ProductContent contains the customer-facing, locale-aware product facts.
// Its image references are resolved into render-safe media only in
// SellingProduct. Video is the optional product video, a managed media code
// like the cover image; the owning backend resolves its render URL.
type ProductContent struct {
	Name         localization.LocalizedName          `json:"name"`
	Descriptions []localization.LocalizedDescription `json:"descriptions,omitempty"`
	Localization *ProductLocalization                `json:"localization,omitempty"`
	Origin       *ProductOrigin                      `json:"origin,omitempty"`
	Images       *Images                             `json:"images,omitempty"`
	Video        *classification.ObjectMediaRef      `json:"video,omitempty"`
}
