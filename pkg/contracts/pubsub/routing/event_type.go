package routing

// EventType names a concrete happening carried inside an EventEnvelope.
// Values are namespaced by aggregate family; new types are additive.
type EventType string

const (
	EventTypeOrderCreated       EventType = "order.created"
	EventTypeOrderPaid          EventType = "order.paid"
	EventTypeOrderStatusChanged EventType = "order.status_changed"
	EventTypeOrderCancelled     EventType = "order.cancelled"
	EventTypeOrderEdited        EventType = "order.edited"
	EventTypePaymentCaptured    EventType = "payment.captured"
	EventTypePaymentFailed      EventType = "payment.failed"
	EventTypeInvoiceIssued      EventType = "invoice.issued"
	EventTypeReceiptGenerated   EventType = "receipt.generated"
	EventTypeRefundRequested    EventType = "refund.requested"
	EventTypeRefundCompleted    EventType = "refund.completed"
	EventTypeRefundFailed       EventType = "refund.failed"
	// EventTypeRefundAlternativeOffered announces a staff alternative offer on
	// a pending refund request, before any refund is executed.
	EventTypeRefundAlternativeOffered EventType = "refund.alternative_offered"
	// EventTypeRefundAlternativeAnswered announces, on refund-events, that
	// staff recorded the customer's answer to an alternative offer on a
	// pending refund request. Its payload is
	// payments.RefundAlternativeAnsweredEvent. It is published before any
	// refund is executed and never announces money movement.
	EventTypeRefundAlternativeAnswered EventType = "refund.alternative_answered"
	// EventTypeRefundRequestClosed announces, on refund-events, that a pending
	// refund request was rejected or cancelled without any refund being
	// executed. Its payload is payments.RefundRequestClosedEvent.
	EventTypeRefundRequestClosed EventType = "refund.request_closed"
	// EventTypePaymentPartRecorded announces, on payment-events, that one
	// part of a POS split-tender order was captured. Its payload is
	// payments.PaymentPartRecordedEvent. payment.captured still means the
	// order is fully paid.
	EventTypePaymentPartRecorded EventType = "payment.part_recorded"
	// EventTypeOrderDeliveryChanged announces, on order-events, that a staff
	// delivery override changed an order's delivery date or time window. Its
	// payload is orders.OrderDeliveryChangedEvent.
	EventTypeOrderDeliveryChanged EventType = "order.delivery_changed"

	EventTypeInventoryLotReceived              EventType = "inventory.lot_received"
	EventTypeInventoryStockBucketChanged       EventType = "inventory.stock_bucket_changed"
	EventTypeInventoryPackageConverted         EventType = "inventory.package_converted"
	EventTypeInventoryQualityAssessed          EventType = "inventory.quality_assessed"
	EventTypeInventoryReservationChanged       EventType = "inventory.reservation_changed"
	EventTypeInventoryStaged                   EventType = "inventory.staged"
	EventTypeInventorySold                     EventType = "inventory.sold"
	EventTypeInventoryPOSSaleCommitted         EventType = "inventory.pos_sale_committed"
	EventTypeInventoryDateMarkThresholdReached EventType = "inventory.date_mark_threshold_reached"
	EventTypeStockLocationAvailabilityChanged  EventType = "stock.location_availability_changed"
	EventTypeStockRestockAlertTriggered        EventType = "stock.restock_alert_triggered"

	EventTypeFulfilmentPackingUpdated  EventType = "fulfilment.packing_updated"
	EventTypeFulfilmentShipped         EventType = "fulfilment.shipped"
	EventTypeFulfilmentDelivered       EventType = "fulfilment.delivered"
	EventTypeFulfilmentCompleted       EventType = "fulfilment.completed"
	EventTypeFulfilmentTrackingUpdated EventType = "fulfilment.tracking_updated"

	EventTypeCustomerRegistered             EventType = "customer.registered"
	EventTypeCustomerProfileUpdated         EventType = "customer.profile_updated"
	EventTypeNotificationPreferencesChanged EventType = "notification.preferences_changed"
	EventTypeNotificationGiftCardDelivered  EventType = "notification.gift_card_delivered"
	EventTypeWalletGiftCardIssued           EventType = "wallet.gift_card_issued"

	EventTypeCatalogBaseCostChanged      EventType = "catalog.base_cost_changed"
	EventTypeCatalogListingChanged       EventType = "catalog.listing_changed"
	EventTypeCatalogProductStatusChanged EventType = "catalog.product_status_changed"

	EventTypeProductSalesPerformanceUpdated EventType = "product.sales_performance_updated"
	EventTypePriceChanged                   EventType = "price.changed"
	EventTypePromotionChanged               EventType = "promotion.changed"
	EventTypeCouponChanged                  EventType = "coupon.changed"
	EventTypeCampaignChanged                EventType = "campaign.changed"
	// EventTypeMembershipTierChanged is Pricing's per-customer effective
	// membership tier change on storefront-events, consumed by Customers.
	EventTypeMembershipTierChanged EventType = "membership.tier_changed"

	EventTypeAnalyticsOrderFact   EventType = "analytics.order_fact"
	EventTypeAnalyticsPaymentFact EventType = "analytics.payment_fact"
	EventTypeAnalyticsRefundFact  EventType = "analytics.refund_fact"
	// EventTypeAnalyticsPackingFact is Supply's immutable per-stage packing
	// fact on fulfilment-events; EventTypeAnalyticsPickingFact is Orders'
	// immutable per-generation picking fact on order-events.
	EventTypeAnalyticsPackingFact EventType = "analytics.packing_fact"
	EventTypeAnalyticsPickingFact EventType = "analytics.picking_fact"

	// EventTypeCustomerStatusChanged is Customers' retail customer status
	// change on customer-events; EventTypeWholesaleApplicationChanged and
	// EventTypeWholesaleOrganisationChanged are its wholesale lifecycle
	// changes on the same topic.
	EventTypeCustomerStatusChanged        EventType = "customer.status_changed"
	EventTypeWholesaleApplicationChanged  EventType = "wholesale.application_changed"
	EventTypeWholesaleOrganisationChanged EventType = "wholesale.organisation_changed"
	// EventTypePersonalisationConsentChanged is Notification's personalisation
	// consent change on customer-events.
	EventTypePersonalisationConsentChanged EventType = "notification.personalisation_consent_changed"

	// EventTypeAnalyticsCouponFact is Pricing's immutable coupon lifecycle
	// fact on storefront-events.
	EventTypeAnalyticsCouponFact EventType = "analytics.coupon_fact"
	// EventTypeAnalyticsStripeFeeFact and EventTypeAnalyticsPOSSessionFact are
	// Payments' immutable facts on payment-events;
	// EventTypeAnalyticsRefundRequestFact is its refund request outcome fact
	// on refund-events.
	EventTypeAnalyticsStripeFeeFact     EventType = "analytics.stripe_fee_fact"
	EventTypeAnalyticsRefundRequestFact EventType = "analytics.refund_request_fact"
	EventTypeAnalyticsPOSSessionFact    EventType = "analytics.pos_session_fact"

	// EventTypePurchaseOrderChanged, EventTypeSupplierChanged and
	// EventTypeReplenishmentSettingChanged are Supply's procurement changes on
	// stock-events.
	EventTypePurchaseOrderChanged        EventType = "procurement.purchase_order_changed"
	EventTypeSupplierChanged             EventType = "procurement.supplier_changed"
	EventTypeReplenishmentSettingChanged EventType = "procurement.replenishment_setting_changed"
	// EventTypeAnalyticsSearchFact is Supply's immutable storefront search
	// fact on search-events.
	EventTypeAnalyticsSearchFact EventType = "analytics.search_fact"
	// EventTypeAnalyticsMessageDeliveryFact and
	// EventTypeAnalyticsMessageEngagementFact are Notification's immutable
	// per-recipient customer message delivery and engagement facts on
	// notification-events.
	EventTypeAnalyticsMessageDeliveryFact   EventType = "analytics.message_delivery_fact"
	EventTypeAnalyticsMessageEngagementFact EventType = "analytics.message_engagement_fact"
	// EventTypeCustomerMerged is Customers' completed, irreversible retail
	// customer merge on customer-events.
	EventTypeCustomerMerged EventType = "customer.merged"
	// EventTypeBitesPostPublished, EventTypeBitesCommentCreated,
	// EventTypeBitesFollowCreated, EventTypeBitesSaveAdded,
	// EventTypeBitesShareOpened and EventTypeBitesRecipePublished are
	// Customers' Bites facts on bites-events.
	EventTypeBitesPostPublished   EventType = "bites.post_published"
	EventTypeBitesCommentCreated  EventType = "bites.comment_created"
	EventTypeBitesFollowCreated   EventType = "bites.follow_created"
	EventTypeBitesSaveAdded       EventType = "bites.save_added"
	EventTypeBitesShareOpened     EventType = "bites.share_opened"
	EventTypeBitesRecipePublished EventType = "bites.recipe_published"
	// EventTypeBitesPostStatusChanged is Customers' fact on bites-events that
	// a published post was hidden, shown again or deleted.
	EventTypeBitesPostStatusChanged EventType = "bites.post_status_changed"
	// EventTypeBitesDeletionRequestDecided is Customers' fact on bites-events
	// that staff approved or rejected a creator's request to delete their own
	// post.
	EventTypeBitesDeletionRequestDecided EventType = "bites.deletion_request_decided"
	// EventTypeBitesRecipeUpdated is Customers' fact on bites-events with the
	// whole current state of a recipe that has been public: on every publish,
	// change and unpublish.
	EventTypeBitesRecipeUpdated EventType = "bites.recipe_updated"
	// EventTypeBitesDailyViewThresholdReached is Insights' fact on
	// bites-events that a customer viewed a configured number of Bites photos
	// in one Melbourne day.
	EventTypeBitesDailyViewThresholdReached EventType = "bites.daily_view_threshold_reached"
	// EventTypeTaskRewardChanged and EventTypeTaskUploadCreditGranted are
	// Pricing's customer task reward facts on storefront-events.
	EventTypeTaskRewardChanged       EventType = "task.reward_changed"
	EventTypeTaskUploadCreditGranted EventType = "task.upload_credit_granted"
)

func (t EventType) IsValid() bool {
	switch t {
	case EventTypeOrderCreated, EventTypeOrderPaid, EventTypeOrderStatusChanged,
		EventTypeOrderCancelled, EventTypeOrderEdited, EventTypeOrderDeliveryChanged,
		EventTypePaymentCaptured, EventTypePaymentFailed, EventTypeInvoiceIssued,
		EventTypeReceiptGenerated,
		EventTypeRefundRequested, EventTypeRefundCompleted, EventTypeRefundFailed, EventTypeRefundAlternativeOffered,
		EventTypeRefundAlternativeAnswered,
		EventTypeRefundRequestClosed, EventTypePaymentPartRecorded,
		EventTypeInventoryLotReceived, EventTypeInventoryStockBucketChanged,
		EventTypeInventoryPackageConverted, EventTypeInventoryQualityAssessed,
		EventTypeInventoryReservationChanged, EventTypeInventoryStaged,
		EventTypeInventorySold, EventTypeInventoryPOSSaleCommitted, EventTypeInventoryDateMarkThresholdReached,
		EventTypeStockLocationAvailabilityChanged, EventTypeStockRestockAlertTriggered,
		EventTypeFulfilmentPackingUpdated, EventTypeFulfilmentShipped,
		EventTypeFulfilmentDelivered, EventTypeFulfilmentCompleted,
		EventTypeFulfilmentTrackingUpdated,
		EventTypeCustomerRegistered, EventTypeCustomerProfileUpdated,
		EventTypeNotificationPreferencesChanged, EventTypeWalletGiftCardIssued, EventTypeNotificationGiftCardDelivered,
		EventTypeCatalogBaseCostChanged, EventTypeCatalogListingChanged,
		EventTypeCatalogProductStatusChanged,
		EventTypeProductSalesPerformanceUpdated,
		EventTypePriceChanged, EventTypePromotionChanged, EventTypeCouponChanged, EventTypeCampaignChanged,
		EventTypeMembershipTierChanged,
		EventTypeAnalyticsOrderFact, EventTypeAnalyticsPaymentFact,
		EventTypeAnalyticsRefundFact, EventTypeAnalyticsPackingFact,
		EventTypeAnalyticsPickingFact,
		EventTypeCustomerStatusChanged, EventTypeWholesaleApplicationChanged,
		EventTypeWholesaleOrganisationChanged, EventTypePersonalisationConsentChanged,
		EventTypeAnalyticsCouponFact, EventTypeAnalyticsStripeFeeFact,
		EventTypeAnalyticsRefundRequestFact, EventTypeAnalyticsPOSSessionFact,
		EventTypePurchaseOrderChanged, EventTypeSupplierChanged,
		EventTypeReplenishmentSettingChanged, EventTypeAnalyticsSearchFact,
		EventTypeAnalyticsMessageDeliveryFact, EventTypeAnalyticsMessageEngagementFact,
		EventTypeCustomerMerged,
		EventTypeBitesPostPublished, EventTypeBitesCommentCreated,
		EventTypeBitesFollowCreated, EventTypeBitesSaveAdded,
		EventTypeBitesShareOpened, EventTypeBitesRecipePublished,
		EventTypeBitesPostStatusChanged, EventTypeBitesRecipeUpdated,
		EventTypeBitesDeletionRequestDecided, EventTypeBitesDailyViewThresholdReached,
		EventTypeTaskRewardChanged, EventTypeTaskUploadCreditGranted:
		return true
	default:
		return false
	}
}

func (t EventType) String() string { return string(t) }
