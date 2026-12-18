package courier_enums

// DeliveryFleetType says who drives a delivery company's deliveries.
// OwnFleet is Potato Mart's own drivers (local delivery); Outsourced is an
// external courier. An empty value on a delivery company was never set and
// reads as OwnFleet, which is how every company was treated before the field
// existed. An empty value on a frozen DeliveryCompanyRef means nothing was
// frozen; it does not mean OwnFleet.
type DeliveryFleetType string

const (
	DeliveryFleetTypeOwnFleet   DeliveryFleetType = "own_fleet"
	DeliveryFleetTypeOutsourced DeliveryFleetType = "outsourced"
)

func (t DeliveryFleetType) IsValid() bool {
	switch t {
	case DeliveryFleetTypeOwnFleet, DeliveryFleetTypeOutsourced:
		return true
	default:
		return false
	}
}

func (t DeliveryFleetType) String() string { return string(t) }
