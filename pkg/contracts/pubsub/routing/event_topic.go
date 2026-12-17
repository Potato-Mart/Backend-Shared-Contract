package routing

// EventTopic identifies a Potato Mart Pub/Sub topic. Domain-fact topics are
// aggregate-family scoped; storefront-events carries customer-safe
// invalidation facts and Pricing's membership tier changes and task rewards,
// which name the customer but no spend or contact data. search-events carries
// Supply's first-party storefront search facts for Insights.
// notification-events carries Notification's per-message delivery and
// engagement facts for Insights and the raw archive. bites-events carries
// Customers' Bites facts (posts, comments, follows, saves, shared links and
// recipes) and Insights' daily view threshold for the same family; its
// payloads hold ids, codes, counts and timestamps only. Every subscriber owns
// its own subscription and DLQ.
type EventTopic string

const (
	EventTopicOrderEvents        EventTopic = "order-events"
	EventTopicPaymentEvents      EventTopic = "payment-events"
	EventTopicRefundEvents       EventTopic = "refund-events"
	EventTopicStockEvents        EventTopic = "stock-events"
	EventTopicFulfilmentEvents   EventTopic = "fulfilment-events"
	EventTopicCustomerEvents     EventTopic = "customer-events"
	EventTopicProductStats       EventTopic = "product-stats"
	EventTopicStorefrontEvents   EventTopic = "storefront-events"
	EventTopicCatalogEvents      EventTopic = "catalog-events"
	EventTopicSearchEvents       EventTopic = "search-events"
	EventTopicNotificationEvents EventTopic = "notification-events"
	EventTopicBitesEvents        EventTopic = "bites-events"
)

func (t EventTopic) IsValid() bool {
	switch t {
	case EventTopicOrderEvents, EventTopicPaymentEvents, EventTopicRefundEvents,
		EventTopicStockEvents, EventTopicFulfilmentEvents, EventTopicCustomerEvents,
		EventTopicProductStats, EventTopicStorefrontEvents, EventTopicCatalogEvents,
		EventTopicSearchEvents, EventTopicNotificationEvents, EventTopicBitesEvents:
		return true
	default:
		return false
	}
}

func (t EventTopic) String() string { return string(t) }
