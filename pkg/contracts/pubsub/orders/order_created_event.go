package orders

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/commerce/commerce_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"
	"time"
)

// OrderCreatedEvent is emitted on the order-events topic when a sales order
// is first recorded. AggregateID is the order number.
type OrderCreatedEvent struct {
	DeferredPayment           *order.DeferredPaymentAuthorization `json:"deferred_payment,omitempty"`
	OrderID                   string                              `json:"order_id"`
	OrderNumber               string                              `json:"order_number"`
	OrderType                 commerce_enums.OrderType            `json:"order_type,omitempty"`
	BuyerUserID               string                              `json:"buyer_user_id,omitempty"`
	RetailCustomerNumber      string                              `json:"retail_customer_number,omitempty"`
	WholesaleOrganisationCode string                              `json:"wholesale_organisation_code,omitempty"`
	// MarketCode, DepotCode, and CountryCode are the denormalized geography
	// the event belongs to. Empty values provide no geographic evidence; a
	// consumer that persists a geographically scoped record must fail closed
	// rather than defaulting them.
	MarketCode  string                `json:"market_code,omitempty"`
	CountryCode geography.CountryCode `json:"country_code,omitempty"`
	DepotCode   string                `json:"depot_code,omitempty"`
	Total       money.Money           `json:"total"`
	CreatedAt   time.Time             `json:"created_at"`
	RequestID   string                `json:"request_id,omitempty"`
	// Revision is the order revision this event announces. Consumers apply
	// an order event only when Revision is newer than the revision they hold;
	// zero means the publisher predates revisions.
	Revision int64 `json:"revision,omitempty"`
	// CampaignID is the marketing campaign the order is attributed to, when
	// Orders attributed one at checkout.
	CampaignID string `json:"campaign_id,omitempty"`
	// SubdivisionCode is the delivery address state or territory code (for
	// example VIC), empty for pickup or when no delivery address is known.
	SubdivisionCode string `json:"subdivision_code,omitempty"`
}
