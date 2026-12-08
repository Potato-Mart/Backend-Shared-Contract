package promotion

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/commerce/commerce_enums"
	geography "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/marketing/audience"
)

// PromotionControls contains reusable application limits and eligibility
// controls. Nil caps mean unlimited. GeographicScope and Channels constrain
// where the promotion is eligible without defining its mechanics.
type PromotionControls struct {
	Priority                       int                        `json:"priority,omitempty"`
	Stackable                      bool                       `json:"stackable,omitempty"`
	MaximumApplications            *int64                     `json:"maximum_applications,omitempty"`
	MaximumApplicationsPerCustomer *int64                     `json:"maximum_applications_per_customer,omitempty"`
	Channels                       []commerce_enums.OrderType `json:"channels,omitempty"`
	GeographicScope                geography.GeographicScope  `json:"geographic_scope"`
	// Audience restricts customer type and client platform independently of
	// order Channels. Nil or omitted dimensions add no audience restriction.
	// This is the offer's own snapshot, not a live campaign reference. Pricing
	// owns eligibility, trusted context, and campaign compatibility validation.
	Audience *audience.Audience `json:"audience,omitempty"`
	// DeliveryDestination restricts redemption to orders delivered to the
	// listed ISO 3166-2 administrative areas or Orders shipping zones. Nil or
	// an empty scope adds no restriction. Coupons enforce it at redemption.
	// Pricing rejects it on promotions until promotions can enforce it,
	// because promotion prices are shown before a delivery address exists.
	// It restricts redemption only, never coupon receiving eligibility.
	DeliveryDestination *geography.DeliveryDestinationScope `json:"delivery_destination,omitempty"`
}
