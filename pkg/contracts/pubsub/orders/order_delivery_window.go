package orders

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/temporal"
)

// OrderDeliveryWindow is one side of an order.delivery_changed fact: the
// delivery date and time window an order held before or after a staff
// delivery override. DeliveryDate is the local delivery date in Timezone
// (IANA); StartAt and EndAt are UTC instants and are absent when the order has
// no time window. Timezone is for display only.
type OrderDeliveryWindow struct {
	DeliveryDate temporal.Date `json:"delivery_date,omitempty"`
	StartAt      *time.Time    `json:"start_at,omitempty"`
	EndAt        *time.Time    `json:"end_at,omitempty"`
	Timezone     string        `json:"timezone,omitempty"`
}
