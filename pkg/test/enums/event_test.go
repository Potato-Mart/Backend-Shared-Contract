package enums_test

import (
	"testing"

	event_enums "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/routing"
)

func TestInventoryAndCommerceEventTypes(t *testing.T) {
	assertStringEnums(t, []enumCase{
		{
			name: "events.EventType",
			valid: []stringEnum{
				event_enums.EventTypeOrderCreated,
				event_enums.EventTypeOrderPaid,
				event_enums.EventTypeOrderStatusChanged,
				event_enums.EventTypeOrderCancelled,
				event_enums.EventTypeOrderEdited,
				event_enums.EventTypeOrderDeliveryChanged,
				event_enums.EventTypePaymentCaptured,
				event_enums.EventTypePaymentFailed,
				event_enums.EventTypeInvoiceIssued,
				event_enums.EventTypeReceiptGenerated,
				event_enums.EventTypeRefundRequested,
				event_enums.EventTypeRefundCompleted,
				event_enums.EventTypeRefundFailed,
				event_enums.EventTypeRefundAlternativeOffered,
				event_enums.EventTypeRefundAlternativeAnswered,
				event_enums.EventTypeRefundRequestClosed,
				event_enums.EventTypePaymentPartRecorded,
				event_enums.EventTypeInventoryLotReceived,
				event_enums.EventTypeInventoryStockBucketChanged,
				event_enums.EventTypeInventoryPackageConverted,
				event_enums.EventTypeInventoryQualityAssessed,
				event_enums.EventTypeInventoryReservationChanged,
				event_enums.EventTypeInventoryStaged,
				event_enums.EventTypeInventorySold,
				event_enums.EventTypeInventoryPOSSaleCommitted,
				event_enums.EventTypeInventoryDateMarkThresholdReached,
				event_enums.EventTypeStockLocationAvailabilityChanged,
				event_enums.EventTypeStockRestockAlertTriggered,
				event_enums.EventTypeFulfilmentPackingUpdated,
				event_enums.EventTypeFulfilmentShipped,
				event_enums.EventTypeFulfilmentDelivered,
				event_enums.EventTypeFulfilmentCompleted,
				event_enums.EventTypeFulfilmentTrackingUpdated,
				event_enums.EventTypeCustomerRegistered,
				event_enums.EventTypeCustomerProfileUpdated,
				event_enums.EventTypeNotificationPreferencesChanged,
				event_enums.EventTypeWalletGiftCardIssued,
				event_enums.EventTypeNotificationGiftCardDelivered,
				event_enums.EventTypeCatalogBaseCostChanged,
				event_enums.EventTypeCatalogListingChanged,
				event_enums.EventTypeCatalogProductStatusChanged,
				event_enums.EventTypeProductSalesPerformanceUpdated,
				event_enums.EventTypePriceChanged,
				event_enums.EventTypePromotionChanged,
				event_enums.EventTypeCouponChanged,
				event_enums.EventTypeCampaignChanged,
				event_enums.EventTypeMembershipTierChanged,
				event_enums.EventTypeAnalyticsOrderFact,
				event_enums.EventTypeAnalyticsPaymentFact,
				event_enums.EventTypeAnalyticsRefundFact,
				event_enums.EventTypeAnalyticsPackingFact,
				event_enums.EventTypeAnalyticsPickingFact,
				event_enums.EventTypeCustomerStatusChanged,
				event_enums.EventTypeWholesaleApplicationChanged,
				event_enums.EventTypeWholesaleOrganisationChanged,
				event_enums.EventTypePersonalisationConsentChanged,
				event_enums.EventTypeAnalyticsCouponFact,
				event_enums.EventTypeAnalyticsStripeFeeFact,
				event_enums.EventTypeAnalyticsRefundRequestFact,
				event_enums.EventTypeAnalyticsPOSSessionFact,
				event_enums.EventTypePurchaseOrderChanged,
				event_enums.EventTypeSupplierChanged,
				event_enums.EventTypeReplenishmentSettingChanged,
				event_enums.EventTypeAnalyticsSearchFact,
				event_enums.EventTypeAnalyticsMessageDeliveryFact,
				event_enums.EventTypeAnalyticsMessageEngagementFact,
				event_enums.EventTypeCustomerMerged,
				event_enums.EventTypeBitesPostPublished,
				event_enums.EventTypeBitesCommentCreated,
				event_enums.EventTypeBitesFollowCreated,
				event_enums.EventTypeBitesSaveAdded,
				event_enums.EventTypeBitesShareOpened,
				event_enums.EventTypeBitesRecipePublished,
				event_enums.EventTypeBitesPostStatusChanged,
				event_enums.EventTypeBitesRecipeUpdated,
				event_enums.EventTypeBitesDeletionRequestDecided,
				event_enums.EventTypeBitesDailyViewThresholdReached,
				event_enums.EventTypeTaskRewardChanged,
				event_enums.EventTypeTaskUploadCreditGranted,
			},
			invalid: event_enums.EventType("__invalid__"),
		},
	})
	if got := event_enums.EventTypeStockLocationAvailabilityChanged.String(); got != "stock.location_availability_changed" {
		t.Fatalf("location availability event type = %q", got)
	}
	for _, retired := range []event_enums.EventType{"inventory.package_pricing_available", "inventory.package_pricing_withdrawn"} {
		if retired.IsValid() {
			t.Fatalf("retired event type %q must not validate", retired)
		}
	}
	if got := event_enums.EventTypeRefundRequestClosed.String(); got != "refund.request_closed" {
		t.Fatalf("refund request closed event type = %q", got)
	}
	if got := event_enums.EventTypeRefundAlternativeAnswered.String(); got != "refund.alternative_answered" {
		t.Fatalf("refund alternative answered event type = %q", got)
	}
	if got := event_enums.EventTopicRefundEvents.String(); got != "refund-events" || !event_enums.EventTopicRefundEvents.IsValid() {
		t.Fatalf("refund topic = %q", got)
	}
	if got := event_enums.EventTypePaymentPartRecorded.String(); got != "payment.part_recorded" {
		t.Fatalf("payment part recorded event type = %q", got)
	}
	if got := event_enums.EventTopicPaymentEvents.String(); got != "payment-events" || !event_enums.EventTopicPaymentEvents.IsValid() {
		t.Fatalf("payment topic = %q", got)
	}
	if got := event_enums.EventTypeCatalogBaseCostChanged.String(); got != "catalog.base_cost_changed" {
		t.Fatalf("catalog base cost event type = %q", got)
	}
	if got := event_enums.EventTypeCatalogListingChanged.String(); got != "catalog.listing_changed" {
		t.Fatalf("catalog listing event type = %q", got)
	}
	if got := event_enums.EventTypeCatalogProductStatusChanged.String(); got != "catalog.product_status_changed" {
		t.Fatalf("catalog product status event type = %q", got)
	}
	if got := event_enums.EventTopicCatalogEvents.String(); got != "catalog-events" || !event_enums.EventTopicCatalogEvents.IsValid() {
		t.Fatalf("catalog topic = %q", got)
	}
	for eventType, want := range map[event_enums.EventType]string{
		event_enums.EventTypeCustomerStatusChanged:          "customer.status_changed",
		event_enums.EventTypeWholesaleApplicationChanged:    "wholesale.application_changed",
		event_enums.EventTypeWholesaleOrganisationChanged:   "wholesale.organisation_changed",
		event_enums.EventTypePersonalisationConsentChanged:  "notification.personalisation_consent_changed",
		event_enums.EventTypeAnalyticsCouponFact:            "analytics.coupon_fact",
		event_enums.EventTypeAnalyticsStripeFeeFact:         "analytics.stripe_fee_fact",
		event_enums.EventTypeAnalyticsRefundRequestFact:     "analytics.refund_request_fact",
		event_enums.EventTypeAnalyticsPOSSessionFact:        "analytics.pos_session_fact",
		event_enums.EventTypePurchaseOrderChanged:           "procurement.purchase_order_changed",
		event_enums.EventTypeSupplierChanged:                "procurement.supplier_changed",
		event_enums.EventTypeReplenishmentSettingChanged:    "procurement.replenishment_setting_changed",
		event_enums.EventTypeAnalyticsSearchFact:            "analytics.search_fact",
		event_enums.EventTypeAnalyticsMessageDeliveryFact:   "analytics.message_delivery_fact",
		event_enums.EventTypeAnalyticsMessageEngagementFact: "analytics.message_engagement_fact",
		event_enums.EventTypeOrderDeliveryChanged:           "order.delivery_changed",
		event_enums.EventTypeCustomerMerged:                 "customer.merged",
		event_enums.EventTypeBitesPostPublished:             "bites.post_published",
		event_enums.EventTypeBitesCommentCreated:            "bites.comment_created",
		event_enums.EventTypeBitesFollowCreated:             "bites.follow_created",
		event_enums.EventTypeBitesSaveAdded:                 "bites.save_added",
		event_enums.EventTypeBitesShareOpened:               "bites.share_opened",
		event_enums.EventTypeBitesRecipePublished:           "bites.recipe_published",
		event_enums.EventTypeBitesPostStatusChanged:         "bites.post_status_changed",
		event_enums.EventTypeBitesRecipeUpdated:             "bites.recipe_updated",
		event_enums.EventTypeBitesDeletionRequestDecided:    "bites.deletion_request_decided",
		event_enums.EventTypeBitesDailyViewThresholdReached: "bites.daily_view_threshold_reached",
		event_enums.EventTypeTaskRewardChanged:              "task.reward_changed",
		event_enums.EventTypeTaskUploadCreditGranted:        "task.upload_credit_granted",
	} {
		if got := eventType.String(); got != want || !eventType.IsValid() {
			t.Fatalf("event type = %q valid=%v, want %q", got, eventType.IsValid(), want)
		}
	}
	if got := event_enums.EventTopicSearchEvents.String(); got != "search-events" || !event_enums.EventTopicSearchEvents.IsValid() {
		t.Fatalf("search topic = %q", got)
	}
	if got := event_enums.EventTopicNotificationEvents.String(); got != "notification-events" || !event_enums.EventTopicNotificationEvents.IsValid() {
		t.Fatalf("notification topic = %q", got)
	}
	if got := event_enums.EventTopicBitesEvents.String(); got != "bites-events" || !event_enums.EventTopicBitesEvents.IsValid() {
		t.Fatalf("bites topic = %q", got)
	}
}
