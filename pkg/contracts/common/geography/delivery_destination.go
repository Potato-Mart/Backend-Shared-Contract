package geography

// DeliveryDestination is the delivery fact Orders sends to Pricing so Pricing
// can match a DeliveryDestinationScope. Orders sends it with the quote, the
// checkout-benefit preview and reserve, and the order amendment calls.
//
// AdministrativeAreaCode is the ISO 3166-2 subdivision code of the order's
// delivery address, for example AU-NSW. ShippingZoneID is the Orders shipping
// zone id the order resolved to, as listed by Orders /v1/shipping/zones.
//
// Both values are verified by Orders from the order's delivery address and
// shipping quote; they are never taken from client input. The whole fact is
// absent for pickup and POS orders, and either value is omitted when Orders
// has not resolved it.
type DeliveryDestination struct {
	AdministrativeAreaCode SubdivisionCode `json:"administrative_area_code,omitempty"`
	ShippingZoneID         string          `json:"shipping_zone_id,omitempty"`
}
