package shipping

// RateCost is what the carrier charges Potato Mart for one delivery on a
// rate. It is staff-only cost configuration: the customer delivery fee never
// reads it, and it must never appear in checkout, storefront or other public
// projections of a rate. Owning services clear it before such a read.
//
// Both parts are optional; when both are present their costs add up. Every
// amount excludes GST, is nonnegative and is in the currency of the rate's
// Price. Orders owns validation and the calculation, including rounding.
type RateCost struct {
	Delivery *RateDeliveryCost `json:"delivery,omitempty"`
	Transfer *RateTransferCost `json:"transfer,omitempty"`
}
