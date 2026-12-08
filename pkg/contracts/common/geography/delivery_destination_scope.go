package geography

// DeliveryDestinationScope restricts an offer to orders delivered to listed
// places. It describes where the order is delivered to, not the fulfilment
// depot that GeographicScope matches.
//
// AdministrativeAreaCodes are ISO 3166-2 subdivision codes of the delivery
// address, for example AU-NSW. ShippingZoneIDs are Orders shipping zone ids,
// as listed by Orders /v1/shipping/zones.
//
// Both lists empty or omitted means no delivery-destination restriction.
// When both lists are set, matching either list is enough. A list matches
// only when the order carries the corresponding DeliveryDestination value, so
// an order with no delivery destination (pickup or POS) matches only an
// unrestricted scope.
type DeliveryDestinationScope struct {
	AdministrativeAreaCodes []SubdivisionCode `json:"administrative_area_codes,omitempty"`
	ShippingZoneIDs         []string          `json:"shipping_zone_ids,omitempty"`
}
