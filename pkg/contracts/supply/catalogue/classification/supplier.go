package classification

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification/classification_enums"
)

// Supplier is the full supplier record. A supplier is an organisation, so it
// carries the complete organisation profile via party.OrganisationDetail
// (which embeds PartyRef for id / name / phone / email, plus registration,
// tax, addresses, branding and other organisation fields).
type Supplier struct {
	party.OrganisationDetail
	GeographicLocation   *geography.Address           `json:"geographic_location,omitempty"`
	AvailableMarketCodes []string                     `json:"available_market_codes,omitempty"`
	AvailableProducts    []SupplierAvailableProduct   `json:"available_products,omitempty"`
	AvailablePromotions  []SupplierAvailablePromotion `json:"available_promotions,omitempty"`
	// FreightMode is how the supplier's goods usually arrive. Empty means not
	// set.
	FreightMode classification_enums.FreightMode `json:"freight_mode,omitempty"`
	// Names is the supplier's name by language, at most one per language. The
	// embedded PartyRef.Name stays the fallback. It lives here because PartyRef
	// also describes people.
	Names []localization.LocalizedName `json:"names,omitempty"`
	audit.AuditFields
}
