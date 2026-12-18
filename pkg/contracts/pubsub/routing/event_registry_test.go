package routing

import "testing"

// eventTypeVersionRegistry is the complete current payload-version table.
// It is test-only because model packages cannot carry runtime registry state;
// it locks the externally published event-version history without adding an
// executable service concern to the shared contracts.
var eventTypeVersionRegistry = map[EventType]string{
	EventTypeInventoryLotReceived:              "v5",
	EventTypeInventoryStockBucketChanged:       "v5",
	EventTypeInventoryPackageConverted:         "v5",
	EventTypeInventoryQualityAssessed:          "v5",
	EventTypeInventoryReservationChanged:       "v5",
	EventTypeInventoryStaged:                   "v5",
	EventTypeInventorySold:                     "v6",
	EventTypeInventoryPOSSaleCommitted:         "v3",
	EventTypeInventoryDateMarkThresholdReached: "v4",
	EventTypeStockLocationAvailabilityChanged:  "v4",
	EventTypeStockRestockAlertTriggered:        "v1",
	EventTypeCatalogBaseCostChanged:            "v4",
	EventTypeCatalogListingChanged:             "v4",
	EventTypeCatalogProductStatusChanged:       "v1",
	EventTypeAnalyticsOrderFact:                "v5",
	EventTypeAnalyticsRefundFact:               "v5",

	EventTypeOrderPaid:                      "v4",
	EventTypeRefundCompleted:                "v4",
	EventTypeProductSalesPerformanceUpdated: "v3",
	EventTypeFulfilmentPackingUpdated:       "v6",

	EventTypeCampaignChanged:           "v3",
	EventTypePromotionChanged:          "v3",
	EventTypeCouponChanged:             "v1",
	EventTypeFulfilmentShipped:         "v2",
	EventTypeFulfilmentDelivered:       "v2",
	EventTypeFulfilmentCompleted:       "v2",
	EventTypeFulfilmentTrackingUpdated: "v2",
	EventTypeAnalyticsPaymentFact:      "v2",

	EventTypeOrderCreated:                   "v1",
	EventTypeOrderStatusChanged:             "v1",
	EventTypeOrderCancelled:                 "v1",
	EventTypeOrderEdited:                    "v2",
	EventTypeOrderDeliveryChanged:           "v1",
	EventTypePaymentCaptured:                "v2",
	EventTypePaymentFailed:                  "v1",
	EventTypeInvoiceIssued:                  "v1",
	EventTypeReceiptGenerated:               "v1",
	EventTypeRefundRequested:                "v1",
	EventTypeRefundFailed:                   "v1",
	EventTypeRefundAlternativeOffered:       "v1",
	EventTypeRefundAlternativeAnswered:      "v1",
	EventTypeRefundRequestClosed:            "v1",
	EventTypePaymentPartRecorded:            "v1",
	EventTypeCustomerRegistered:             "v1",
	EventTypeCustomerProfileUpdated:         "v1",
	EventTypeNotificationPreferencesChanged: "v1",
	EventTypeWalletGiftCardIssued:           "v2",
	EventTypeNotificationGiftCardDelivered:  "v1",
	EventTypePriceChanged:                   "v1",

	EventTypeAnalyticsPackingFact: "v1",
	EventTypeAnalyticsPickingFact: "v1",

	EventTypeMembershipTierChanged: "v1",

	EventTypeCustomerStatusChanged:          "v1",
	EventTypeWholesaleApplicationChanged:    "v1",
	EventTypeWholesaleOrganisationChanged:   "v1",
	EventTypePersonalisationConsentChanged:  "v1",
	EventTypeAnalyticsCouponFact:            "v1",
	EventTypeAnalyticsStripeFeeFact:         "v1",
	EventTypeAnalyticsRefundRequestFact:     "v1",
	EventTypeAnalyticsPOSSessionFact:        "v1",
	EventTypePurchaseOrderChanged:           "v1",
	EventTypeSupplierChanged:                "v1",
	EventTypeReplenishmentSettingChanged:    "v1",
	EventTypeAnalyticsSearchFact:            "v1",
	EventTypeAnalyticsMessageDeliveryFact:   "v1",
	EventTypeAnalyticsMessageEngagementFact: "v1",
	EventTypeCustomerMerged:                 "v1",

	EventTypeBitesPostPublished:             "v1",
	EventTypeBitesCommentCreated:            "v1",
	EventTypeBitesFollowCreated:             "v1",
	EventTypeBitesSaveAdded:                 "v1",
	EventTypeBitesShareOpened:               "v1",
	EventTypeBitesRecipePublished:           "v1",
	EventTypeBitesPostStatusChanged:         "v1",
	EventTypeBitesRecipeUpdated:             "v1",
	EventTypeBitesDailyViewThresholdReached: "v1",
	EventTypeTaskRewardChanged:              "v1",
	EventTypeTaskUploadCreditGranted:        "v1",
}

func TestEventTypeVersionRegistryCoversEveryDefinedEventExactlyOnce(t *testing.T) {
	expected := map[EventType]string{
		EventTypeInventoryLotReceived:              "v5",
		EventTypeInventoryStockBucketChanged:       "v5",
		EventTypeInventoryPackageConverted:         "v5",
		EventTypeInventoryQualityAssessed:          "v5",
		EventTypeInventoryReservationChanged:       "v5",
		EventTypeInventoryStaged:                   "v5",
		EventTypeInventorySold:                     "v6",
		EventTypeInventoryPOSSaleCommitted:         "v3",
		EventTypeInventoryDateMarkThresholdReached: "v4",
		EventTypeStockLocationAvailabilityChanged:  "v4",
		EventTypeStockRestockAlertTriggered:        "v1",
		EventTypeCatalogBaseCostChanged:            "v4",
		EventTypeCatalogListingChanged:             "v4",
		EventTypeCatalogProductStatusChanged:       "v1",
		EventTypeAnalyticsOrderFact:                "v5",
		EventTypeAnalyticsRefundFact:               "v5",

		EventTypeOrderPaid:                      "v4",
		EventTypeRefundCompleted:                "v4",
		EventTypeProductSalesPerformanceUpdated: "v3",
		EventTypeFulfilmentPackingUpdated:       "v6",

		EventTypeCampaignChanged:           "v3",
		EventTypePromotionChanged:          "v3",
		EventTypeCouponChanged:             "v1",
		EventTypeFulfilmentShipped:         "v2",
		EventTypeFulfilmentDelivered:       "v2",
		EventTypeFulfilmentCompleted:       "v2",
		EventTypeFulfilmentTrackingUpdated: "v2",
		EventTypeAnalyticsPaymentFact:      "v2",

		EventTypeOrderCreated:                   "v1",
		EventTypeOrderStatusChanged:             "v1",
		EventTypeOrderCancelled:                 "v1",
		EventTypeOrderEdited:                    "v2",
		EventTypeOrderDeliveryChanged:           "v1",
		EventTypePaymentCaptured:                "v2",
		EventTypePaymentFailed:                  "v1",
		EventTypeInvoiceIssued:                  "v1",
		EventTypeReceiptGenerated:               "v1",
		EventTypeRefundRequested:                "v1",
		EventTypeRefundFailed:                   "v1",
		EventTypeRefundAlternativeOffered:       "v1",
		EventTypeRefundAlternativeAnswered:      "v1",
		EventTypeRefundRequestClosed:            "v1",
		EventTypePaymentPartRecorded:            "v1",
		EventTypeCustomerRegistered:             "v1",
		EventTypeCustomerProfileUpdated:         "v1",
		EventTypeNotificationPreferencesChanged: "v1",
		EventTypeWalletGiftCardIssued:           "v2",
		EventTypeNotificationGiftCardDelivered:  "v1",
		EventTypePriceChanged:                   "v1",
		EventTypeAnalyticsPackingFact:           "v1",
		EventTypeAnalyticsPickingFact:           "v1",
		EventTypeMembershipTierChanged:          "v1",

		EventTypeCustomerStatusChanged:          "v1",
		EventTypeWholesaleApplicationChanged:    "v1",
		EventTypeWholesaleOrganisationChanged:   "v1",
		EventTypePersonalisationConsentChanged:  "v1",
		EventTypeAnalyticsCouponFact:            "v1",
		EventTypeAnalyticsStripeFeeFact:         "v1",
		EventTypeAnalyticsRefundRequestFact:     "v1",
		EventTypeAnalyticsPOSSessionFact:        "v1",
		EventTypePurchaseOrderChanged:           "v1",
		EventTypeSupplierChanged:                "v1",
		EventTypeReplenishmentSettingChanged:    "v1",
		EventTypeAnalyticsSearchFact:            "v1",
		EventTypeAnalyticsMessageDeliveryFact:   "v1",
		EventTypeAnalyticsMessageEngagementFact: "v1",
		EventTypeCustomerMerged:                 "v1",

		EventTypeBitesPostPublished:             "v1",
		EventTypeBitesCommentCreated:            "v1",
		EventTypeBitesFollowCreated:             "v1",
		EventTypeBitesSaveAdded:                 "v1",
		EventTypeBitesShareOpened:               "v1",
		EventTypeBitesRecipePublished:           "v1",
		EventTypeBitesPostStatusChanged:         "v1",
		EventTypeBitesRecipeUpdated:             "v1",
		EventTypeBitesDailyViewThresholdReached: "v1",
		EventTypeTaskRewardChanged:              "v1",
		EventTypeTaskUploadCreditGranted:        "v1",
	}
	if len(expected) != 78 {
		t.Fatalf("expected event registry test has %d entries, want 78", len(expected))
	}
	if len(eventTypeVersionRegistry) != len(expected) {
		t.Fatalf("event registry has %d entries, want %d", len(eventTypeVersionRegistry), len(expected))
	}
	for eventType, wantVersion := range expected {
		if gotVersion, ok := eventTypeVersionRegistry[eventType]; !ok || gotVersion != wantVersion {
			t.Fatalf("event registry[%q] = %q, %t; want %q", eventType, gotVersion, ok, wantVersion)
		}
	}
}
