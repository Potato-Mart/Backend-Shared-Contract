package pricing

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
)

// CouponFact is Pricing's immutable analytical fact for one coupon lifecycle
// step (analytics.coupon_fact on storefront-events). Action is ISSUED,
// ASSIGNED, REDEEMED or VOIDED. AssignmentID and RetailCustomerNumber are set
// once the coupon is assigned to a customer, and OrderNumber when it is
// redeemed. The same FactID always carries the same content.
type CouponFact struct {
	FactID               string                `json:"fact_id"`
	CouponID             string                `json:"coupon_id"`
	CouponCode           string                `json:"coupon_code,omitempty"`
	AssignmentID         string                `json:"assignment_id,omitempty"`
	Action               string                `json:"action"`
	RetailCustomerNumber string                `json:"retail_customer_number,omitempty"`
	OrderNumber          string                `json:"order_number,omitempty"`
	MarketCode           string                `json:"market_code,omitempty"`
	CountryCode          geography.CountryCode `json:"country_code,omitempty"`
	AcquisitionSource    string                `json:"acquisition_source,omitempty"`
	FactOccurredAt       time.Time             `json:"fact_occurred_at"`
}
