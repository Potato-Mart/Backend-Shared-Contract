package orders

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping/shipping_enums"
)

// OrderDeliveryChangedEvent is the completed fact, on the order-events topic
// (event_version v1), that a staff delivery override changed an order's
// delivery date or time window. Orders publishes it in the override's
// transaction, including after shipment, and never for a change of delivery
// method, company or fee alone, for a replayed override or for a cancelled
// order. Consumers notify the customer; there is no opt-out flag. OverrideKey
// identifies the staff override and is the notification dedupe key.
type OrderDeliveryChangedEvent struct {
	OrderID              string `json:"order_id"`
	OrderNumber          string `json:"order_number"`
	RetailCustomerNumber string `json:"retail_customer_number,omitempty"`
	OrganisationAccessID string `json:"organisation_access_id,omitempty"`
	// Empty geography provides no scope evidence; consumers persisting a
	// geographically scoped record must fail closed rather than infer it.
	MarketCode     string                        `json:"market_code,omitempty"`
	CountryCode    geography.CountryCode         `json:"country_code,omitempty"`
	DepotCode      string                        `json:"depot_code,omitempty"`
	DeliveryMethod shipping_enums.DeliveryMethod `json:"delivery_method,omitempty"`
	Previous       OrderDeliveryWindow           `json:"previous"`
	Revised        OrderDeliveryWindow           `json:"revised"`
	ChangedAt      time.Time                     `json:"changed_at"`
	OverrideKey    string                        `json:"override_key"`
}
