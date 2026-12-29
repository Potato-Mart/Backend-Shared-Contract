package shipping_enums

// DeliveryCategory is who gets an order to its buyer, as Orders classifies it
// for the staff order list and for revenue reports. Orders derives it from the
// channel, the fulfilment intent, the DeliveryMethod and the delivery company,
// so it is not the same as DeliveryMethod: a delivery order is local or
// outsourced depending on its company. An order that is not carried to anyone,
// such as a digital gift card order, has no category.
type DeliveryCategory string

const (
	// DeliveryCategoryPOS is bought and carried away in store.
	DeliveryCategoryPOS DeliveryCategory = "pos"
	// DeliveryCategoryPickup is ordered ahead and collected by the buyer.
	DeliveryCategoryPickup DeliveryCategory = "pickup"
	// DeliveryCategoryLocal is delivered to the buyer by our own or partner
	// fleet, or by a delivery whose company is not an outsourced courier or is
	// not named yet.
	DeliveryCategoryLocal DeliveryCategory = "local"
	// DeliveryCategoryOutsourced is delivered by an outsourced courier company.
	DeliveryCategoryOutsourced DeliveryCategory = "outsourced"
)

// IsValid reports whether c is a known DeliveryCategory.
func (c DeliveryCategory) IsValid() bool {
	switch c {
	case DeliveryCategoryPOS, DeliveryCategoryPickup, DeliveryCategoryLocal, DeliveryCategoryOutsourced:
		return true
	}
	return false
}

func (c DeliveryCategory) String() string { return string(c) }
