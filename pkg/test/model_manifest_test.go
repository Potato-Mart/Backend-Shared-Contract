package pkg_test

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// v32ModelPackageManifest retains the completed pre-v33 package inventory
// for the migration review. The active v33 inventory follows it.
var v32ModelPackageManifest = map[string]string{
	"contracts/common/audit":                                     "record,value",
	"contracts/common/commerce/commerce_enums":                   "enum",
	"contracts/common/device":                                    "record",
	"contracts/common/geography":                                 "record,value",
	"contracts/common/geography/geography_enums":                 "enum",
	"contracts/common/geometry":                                  "value",
	"contracts/common/identity":                                  "record",
	"contracts/common/identity/identity_enums":                   "enum",
	"contracts/common/localization":                              "value",
	"contracts/common/measurement":                               "value",
	"contracts/common/metadata":                                  "value",
	"contracts/common/money":                                     "value",
	"contracts/common/packaging":                                 "record,value",
	"contracts/common/packaging/packaging_enums":                 "enum",
	"contracts/common/party":                                     "record,value",
	"contracts/common/security":                                  "event,record,value",
	"contracts/common/security/security_enums":                   "enum",
	"contracts/common/temporal":                                  "value",
	"contracts/customers/retail":                                 "entity,event,record,snapshot",
	"contracts/customers/retail/retail_enums":                    "enum",
	"contracts/customers/wholesale":                              "entity,record,snapshot,value",
	"contracts/customers/wholesale/wholesale_enums":              "enum",
	"contracts/identity/access":                                  "event,record,session",
	"contracts/identity/access/access_enums":                     "enum",
	"contracts/identity/account":                                 "entity,event,record",
	"contracts/identity/account/account_enums":                   "enum",
	"contracts/identity/role":                                    "entity,event,record,value",
	"contracts/identity/role/role_enums":                         "enum",
	"contracts/insights/analytics":                               "record",
	"contracts/insights/analytics/analytics_enums":               "enum",
	"contracts/insights/marketing":                               "record",
	"contracts/insights/marketing/marketing_enums":               "enum",
	"contracts/marketing/campaign":                               "entity,record",
	"contracts/marketing/campaign/campaign_enums":                "enum",
	"contracts/marketing/message":                                "entity,record",
	"contracts/marketing/message/message_enums":                  "enum",
	"contracts/notifications":                                    "entity,record,value",
	"contracts/notifications/notification_enums":                 "enum",
	"contracts/orders/order":                                     "entity,event,snapshot,record",
	"contracts/orders/order/order_enums":                         "enum",
	"contracts/orders/pos":                                       "entity,record,snapshot",
	"contracts/orders/pos/pos_enums":                             "enum",
	"contracts/orders/shipping":                                  "record,value",
	"contracts/orders/shipping/shipping_enums":                   "enum",
	"contracts/payments/payment":                                 "entity,event,snapshot,record,value",
	"contracts/payments/payment/payment_enums":                   "enum",
	"contracts/payments/settlement":                              "entity,event,snapshot,record,value",
	"contracts/payments/settlement/settlement_enums":             "enum",
	"contracts/payments/terminal":                                "entity,event,snapshot,record,value",
	"contracts/payments/terminal/terminal_enums":                 "enum",
	"contracts/pricing/benefit":                                  "value",
	"contracts/pricing/benefit/benefit_enums":                    "enum",
	"contracts/pricing/market":                                   "entity",
	"contracts/pricing/market/market_enums":                      "enum",
	"contracts/pricing/membership":                               "entity,record,value",
	"contracts/pricing/membership/membership_enums":              "enum",
	"contracts/pricing/pricebook":                                "entity,record",
	"contracts/pricing/pricebook/pricebook_enums":                "enum",
	"contracts/pricing/promotion":                                "entity,event,record,value",
	"contracts/pricing/promotion/promotion_enums":                "enum",
	"contracts/pricing/quote":                                    "snapshot,value",
	"contracts/pricing/quote/quote_enums":                        "enum",
	"contracts/pricing/wallet":                                   "entity,record,snapshot,value",
	"contracts/pricing/wallet/wallet_enums":                      "enum",
	"contracts/pubsub/envelop":                                   "record",
	"contracts/pubsub/event":                                     "event,record",
	"contracts/pubsub/event/event_enums":                         "enum",
	"contracts/customers/review":                                 "entity,record,value",
	"contracts/customers/review/review_enums":                    "enum",
	"contracts/supply/classification":                            "entity,record,value",
	"contracts/supply/cost":                                      "entity,record",
	"contracts/supply/classification/classification_enums":       "enum",
	"contracts/supply/import_compliance":                         "entity,record,snapshot,value",
	"contracts/supply/import_compliance/import_compliance_enums": "enum",
	"contracts/supply/listing":                                   "entity,record,snapshot,value",
	"contracts/supply/listing/listing_enums":                     "enum",
	"contracts/supply/operations":                                "entity,event,record,snapshot,value",
	"contracts/supply/product":                                   "entity,event,snapshot,value",
	"contracts/supply/product/product_enums":                     "enum",
	"contracts/supply/purchase":                                  "entity,record",
	"contracts/supply/purchase/purchase_enums":                   "enum",
	"contracts/supply/warehouse":                                 "entity,event,record,snapshot,value",
	"contracts/supply/warehouse/warehouse_enums":                 "enum",
	"contracts/supply/wish":                                      "entity,record,value",
	"contracts/supply/wish/wish_enums":                           "enum",
}

// v33ModelPackageManifest classifies every populated v33 production package.
// Adding an exported type changes the digest below and requires an explicit
// manifest review instead of silently expanding the contract surface.
var v33ModelPackageManifest = map[string]string{
	"contracts/pricing/listing":                                      "record",
	"contracts/pricing/listing/listing_enums":                        "enum",
	"contracts/common/audit":                                         "record",
	"contracts/common/commerce/commerce_enums":                       "enum",
	"contracts/common/device":                                        "record",
	"contracts/common/geography":                                     "record",
	"contracts/common/geography/geography_enums":                     "enum",
	"contracts/common/geometry":                                      "record",
	"contracts/common/identity":                                      "record",
	"contracts/common/identity/identity_enums":                       "enum",
	"contracts/common/localization":                                  "record",
	"contracts/common/measurement":                                   "record",
	"contracts/common/measurement/measurement_enums":                 "enum",
	"contracts/common/metadata":                                      "record",
	"contracts/common/money":                                         "record",
	"contracts/common/packaging":                                     "record",
	"contracts/common/packaging/packaging_enums":                     "enum",
	"contracts/common/party":                                         "record",
	"contracts/common/security":                                      "record",
	"contracts/common/security/security_enums":                       "enum",
	"contracts/common/temporal":                                      "record",
	"contracts/common/temporal/temporal_enums":                       "enum",
	"contracts/customers/bites":                                      "record",
	"contracts/customers/group":                                      "record",
	"contracts/customers/group/group_enums":                          "enum",
	"contracts/customers/preference":                                 "record",
	"contracts/customers/preference/preference_enums":                "enum",
	"contracts/customers/retail":                                     "record",
	"contracts/customers/retail/retail_enums":                        "enum",
	"contracts/customers/wholesale":                                  "record",
	"contracts/customers/wholesale/wholesale_enums":                  "enum",
	"contracts/identity/access":                                      "record",
	"contracts/identity/access/access_enums":                         "enum",
	"contracts/identity/account":                                     "record",
	"contracts/identity/account/account_enums":                       "enum",
	"contracts/identity/authorisation":                               "record",
	"contracts/identity/authorisation/role_enums":                    "enum",
	"contracts/insights/analytics":                                   "record",
	"contracts/insights/analytics/analytics_enums":                   "enum",
	"contracts/insights/customer":                                    "record",
	"contracts/insights/sales":                                       "record",
	"contracts/insights/rankings":                                    "record",
	"contracts/insights/ads":                                         "record",
	"contracts/insights/ads/ads_enums":                               "enum",
	"contracts/marketing/audience/audience_enums":                    "enum",
	"contracts/marketing/audience":                                   "record",
	"contracts/marketing/campaign":                                   "record",
	"contracts/marketing/campaign/campaign_enums":                    "enum",
	"contracts/marketing/message":                                    "record",
	"contracts/marketing/message/message_enums":                      "enum",
	"contracts/notification/core":                                    "record",
	"contracts/notification/core/notification_enums":                 "enum",
	"contracts/notification/delivery":                                "record",
	"contracts/notification/email":                                   "record",
	"contracts/notification/link":                                    "record",
	"contracts/notification/link/link_enums":                         "enum",
	"contracts/notification/message":                                 "record",
	"contracts/notification/message/message_enums":                   "enum",
	"contracts/notification/preference":                              "record",
	"contracts/notification/push":                                    "record",
	"contracts/notification/sms":                                     "record",
	"contracts/notification/template":                                "record",
	"contracts/notification/template/template_enums":                 "enum",
	"contracts/orders/buyer":                                         "record",
	"contracts/orders/cart":                                          "record",
	"contracts/orders/fulfilment":                                    "record",
	"contracts/orders/group_order":                                   "record",
	"contracts/orders/group_order/group_order_enums":                 "enum",
	"contracts/orders/order":                                         "record",
	"contracts/orders/order/order_enums":                             "enum",
	"contracts/orders/shipping":                                      "record",
	"contracts/orders/shipping/shipping_enums":                       "enum",
	"contracts/orders/subscription":                                  "record",
	"contracts/orders/subscription/subscription_enums":               "enum",
	"contracts/payments/merchant":                                    "record",
	"contracts/payments/payment":                                     "record",
	"contracts/payments/payment/payment_enums":                       "enum",
	"contracts/payments/provider":                                    "record",
	"contracts/payments/receipt":                                     "record",
	"contracts/payments/register":                                    "record",
	"contracts/payments/register/register_enums":                     "enum",
	"contracts/payments/settlement":                                  "record",
	"contracts/payments/settlement/settlement_enums":                 "enum",
	"contracts/payments/terminal":                                    "record",
	"contracts/payments/terminal/terminal_enums":                     "enum",
	"contracts/pricing/benefit":                                      "record",
	"contracts/pricing/benefit/benefit_enums":                        "enum",
	"contracts/pricing/coupon":                                       "record",
	"contracts/pricing/coupon/coupon_enums":                          "enum",
	"contracts/pricing/market":                                       "record",
	"contracts/pricing/market/market_enums":                          "enum",
	"contracts/pricing/membership":                                   "record",
	"contracts/pricing/membership/membership_enums":                  "enum",
	"contracts/pricing/pricebook":                                    "record",
	"contracts/pricing/pricebook/pricebook_enums":                    "enum",
	"contracts/pricing/promotion":                                    "record",
	"contracts/pricing/promotion/promotion_enums":                    "enum",
	"contracts/pricing/quote":                                        "record",
	"contracts/pricing/quote/quote_enums":                            "enum",
	"contracts/pricing/tax":                                          "record",
	"contracts/pricing/wallet/balance":                               "record",
	"contracts/pricing/wallet/giftcard":                              "record",
	"contracts/pricing/wallet/ledger":                                "record",
	"contracts/pricing/wallet/points":                                "record",
	"contracts/pricing/wallet/reservation":                           "record",
	"contracts/pricing/wallet/reward":                                "record",
	"contracts/pricing/wallet/wallet_enums":                          "enum",
	"contracts/pubsub/customers":                                     "record",
	"contracts/pubsub/customers/bites_enums":                         "enum",
	"contracts/pubsub/envelope":                                      "record",
	"contracts/pubsub/insights":                                      "record",
	"contracts/pubsub/notification":                                  "record",
	"contracts/pubsub/orders":                                        "record",
	"contracts/pubsub/payments":                                      "record",
	"contracts/pubsub/pricing":                                       "record",
	"contracts/pubsub/pricing/promotion_enums":                       "enum",
	"contracts/pubsub/pricing/task_enums":                            "enum",
	"contracts/pubsub/routing":                                       "enum",
	"contracts/pubsub/supply":                                        "record",
	"contracts/pubsub/supply/supply_enums":                           "enum",
	"contracts/supply/catalogue/classification":                      "record",
	"contracts/supply/catalogue/classification/classification_enums": "enum",
	"contracts/supply/catalogue/favourite":                           "record",
	"contracts/supply/catalogue/favourite/favourite_enums":           "enum",
	"contracts/supply/catalogue/listing":                             "record",
	"contracts/supply/catalogue/product":                             "record",
	"contracts/supply/catalogue/product/product_enums":               "enum",
	"contracts/supply/catalogue/review":                              "record",
	"contracts/supply/catalogue/review/review_enums":                 "enum",
	"contracts/supply/catalogue/selection":                           "record",
	"contracts/supply/catalogue/selection/selection_enums":           "enum",
	"contracts/supply/catalogue/wish":                                "record",
	"contracts/supply/catalogue/wish/wish_enums":                     "enum",
	"contracts/supply/compliance":                                    "record",
	"contracts/supply/compliance/compliance_enums":                   "enum",
	"contracts/supply/forecasting":                                   "record",
	"contracts/supply/courier":                                       "record",
	"contracts/supply/courier/courier_enums":                         "enum",
	"contracts/supply/forecasting/marketing_enums":                   "enum",
	"contracts/supply/fulfilment":                                    "record",
	"contracts/supply/inventory":                                     "record",
	"contracts/supply/procurement":                                   "record",
	"contracts/supply/procurement/purchase_enums":                    "enum",
	"contracts/supply/warehouse":                                     "record",
	"contracts/supply/warehouse/warehouse_enums":                     "enum",
}

var modelPackageManifest map[string]string

// The digest captures package|class|TypeName triples after excluding
// service-local DTO, workflow, persistence, provider-diagnostic, migration,
// and build-metadata surfaces. Field-only changes are locked by JSON-shape and
// retired-symbol tests instead.
// Courier company/configuration records, frozen delivery selections and their
// leaf enums are additive. V35.1 adds order delivery and fulfilment-evidence
// records in existing packages; delivery, marketing, pricing and localization
// types retain their package ownership. V36.0 adds non-sensitive
// DeliveryAuthenticationMethodRequirements; V36.1 adds provider settings,
// custom metadata and privileged provider credential extension records to the
// existing courier package. V37 adds frozen promotion target package allocation
// and committed order edit payload records in existing owned packages. V37.1
// adds provider-neutral courier request-configuration value models and enums.
// V39.3 adds Pricing-owned TierRefundProof and its finite basis enum.
// V40 removes duplicate Supply commercial listing models/enums and places
// their single event definition under Pricing. Supply stock evidence remains.
// V41 adds the strict AgeComparison enum for retail purchase restrictions.
// V45 removes the voucher instrument, status, reservation and order snapshot.
// Reward tier-issuance fields are retired separately by the V45 field-surface test.
// V45.3 adds the Supply-owned StockRestockAlertTriggeredEvent payload.
// V45.4 adds Supply-owned ProductSelection records and their leaf enums.
// V45.5 adds the NetContentUnit leaf enum beside the open MeasurementUnit.
// V46 replaces campaign presentation, coupon acquisition and entitlement models,
// separates offer and campaign audience enums, and introduces typed offer links.
// V47 replaces independent picking-list records with an order-based process and packing record.
// V48 adds the sale-evidence union and separate backorder and POS merchandise snapshots.
// Offline sale evidence models are recorded by Orders and Pricing, and the
// cached-book merchandise evidence belongs to Supply's listing domain.
// V53.1 adds the Pricing-owned selling-promotion discount value and its leaf
// discount-kind enum; the existing promotion display only gains optional fields.
// V53.2 adds Pricing-owned quote source and promotion allocation evidence.
// V53.3 adds unit-level source and retained amendment adjustment evidence.
// V53.6 adds versioned all-line and tax-group administrative evidence.
// V53.7 adds ordered promotion stage, group, rounding, and lineage evidence.
// V53.9 adds promotion saving and cart progress evidence and its leaf status
// enum; existing promotion, display, and order models only gain optional fields.
// V53.11 adds Pricing-owned customer-safe selling-promotion terms and gift tier
// terms; the existing promotion display only gains an optional field.
// V53.12 adds the separate mixed gift-card and cash rounding record.
// V53.13 adds the Supply-owned CatalogProductStatusChangedEvent payload.
// V53.14 adds Supply-owned carrier booking attempt, summary, edits, time window
// and redacted request summary records with outcome and error-code leaf enums,
// and the packing discrepancy withdrawal record with its method leaf enum.
// V53.16 adds the Payments-owned refund alternative event and line records.
// V53.18 adds the Payments-owned bank-transfer payment reference, customer and
// evidence records with the confirmation-status leaf enum; the payment
// reference and register session only gain optional fields.
// V53.20 adds the Pricing-owned customer-safe PromotionPublication read record.
// V53.23 adds the Pricing-owned cart manual discount evidence, its line
// allocation and mode leaf enum, the Orders cart selection and the
// actor-free receipt line; existing models only gain optional fields.
// V53.24 adds the retired workforce role-key leaf enum, the Supply-owned
// packing fact with its line, storage-total and stage-group leaf enum, and the
// Orders-owned picking fact with its line, picker and picker-line records.
// V53.25 adds the Pricing-owned promotion gift option and gift decision
// records; PromotionProgress and the issuance-source enum only gain optional
// fields and a value.
// V53.26 adds the Pricing-owned MembershipTierChangedEvent payload and its
// tier-change reason leaf enum.
// V53.27 adds the Supply-owned DepotSupportLink and ShopRefillLevel records.
// V53.28 adds the DepotSupportReceivingLocation record (one shop receiving
// location per storage type on a support link).
// V53.29 adds the location-only LocationStorageType leaf enum (MIXED is
// reserved for the system goods pool); the reversal status, movement type and
// PurchaseReceipt fields are values and optional fields only.
// V53.30 adds the PurchaseOrderCasePlanEntry and WMSDraftItemMove records and
// the WMSDraftItemMoveStep leaf enum; existing location, purchase order,
// draft item and lot models only gain optional fields.
// V53.32 adds the Supply-owned CarrierManualAction, CarrierBookingSupersession
// and ShipmentWarning records, the Payments-owned PaymentCorrectionSummary
// record, and the StatusHistoryKind, PaymentCorrectionWarning,
// ShipmentWarningCode, CarrierManualActionKind, CarrierManualActionStatus,
// CarrierCancellationOutcome and InventoryLotReceivedCause leaf enums; order
// status history, payment, shipment, booking attempt and lot-received event
// models only gain optional fields.
// V53.34 adds the Supply-owned PackingShortageSettlement and
// PackingShortageSettlementReversal records and the
// PackingShortageSettlementReason, PackingShortageSettlementStatus and
// PackingShortageSettlementReversalCause leaf enums; PackingDiscrepancy only
// gains the optional settlements list.
// V53.35 adds the Supply-owned MarketSalePolicy record, the
// PastDateMarkNotice value and the SellPastDateMarkPolicy and
// SellPastDateMarkOverride leaf enums.
// V53.36 adds the Orders-owned CartGiftCardIssueLine and OrderGiftCardIssue
// records with the GiftCardIssueStatus leaf enum, the Payments-owned
// RefundRequestClosedEvent payload and RefundGiftCardReversal record, and the
// Supply-owned PurchaseReceiptItemReversal and PurchaseOrderItemReplacement
// records with the PurchaseOrderItemReplacementReason leaf enum; Cart, Order,
// the refund events, the packing shortage settlement records and the purchase
// order and receipt lines only gain optional fields, and existing enums only
// gain values.
// V53.37 adds split tender: the Orders-owned TenderPlanSnapshot and
// TenderPlanPart records with the TenderPartStatus leaf enum, the
// Payments-owned SplitTenderCashRoundingSnapshot receipt record, the
// PaymentPartRecordedEvent payload with the CapturedTender and
// RefundPaymentAllocation records, and the Orders-owned OrderPaidTender
// record; Order, Payment, the customer payment allocation and summary, the
// receipt, the register session totals and the payment.captured, order.paid
// and refund.completed payloads only gain optional fields, and the event type
// enum only gains payment.part_recorded.
// V53.41 adds the Supply-owned PackageSubstitutionPart record and the
// PackageSubstitutionReason leaf enum for cases assembled from loose units;
// PackageSubstitutionSnapshot only gains the optional parts list.
// V53.46 adds the OrderItemPromotionAllocation value to insights sales.
// V53.49 adds the Supply-owned DepotPickupHours value and the common
// DayOfWeek leaf enum; Depot only gains optional pickup fields.
// V53.50 adds no exported type; Product only gains the barcode_exempt flag.
// V53.51 adds the Supply-owned StockLocationRole, ReceiptCorrectionReason and
// FreightMode leaf enums; StockLocation, StockMovement, PurchaseReceiptItem
// and Supplier only gain optional typed fields.
// V53.52 adds the Pricing-owned SellingQuickSaleDisplay value; the selling
// price and promotion displays only gain optional fields.
// V53.53 adds the Orders-owned DeliveryTimeBand leaf enum; DeliverySlot and
// DeliverySelection only gain optional time-band and acknowledgement fields.
// V53.54 adds the Payments-owned GiftCardRefundPart record and the
// Pricing-owned TierDisplayColour leaf enum; RefundCompletedEvent and
// TierProgressTier only gain optional fields.
// V53.55 adds the paid-advertising surface: the Insights-owned
// contracts/insights/ads package (performance rows, buckets and totals, sync
// state, connection and account, budget, bidding, targeting summary,
// schedule, change set and change record, tracking settings with its
// attribution policy and guardrails, health check, page post, draft,
// placement, creative, copy and landing, entity ref, attributed order and its
// summary, conversion withdrawal and delivery estimate) with its
// ads_enums leaf package, the Orders-owned AdClick, AdClickSnapshot,
// AdConsent and AdAttribution records, and the Payments-owned
// RefundAlternativeAnsweredEvent payload with the RefundAlternativeDecision
// leaf enum; Order, the order.paid, order.cancelled and refund.completed
// payloads only gain optional fields, and the event type enum only gains
// refund.alternative_answered.
// V53.56 adds the Orders-owned PlacedByStaff record; Order only gains an
// optional field.
// V53.57 adds the shared PricePolicy leaf enum (keep, override) to
// commerce_enums for package option switching.
// V53.58 adds the analytics and personalisation event surface: the
// Customers-owned CustomerStatusChangedEvent, WholesaleApplicationChangedEvent
// and WholesaleOrganisationChangedEvent payloads, the Notification-owned
// PersonalisationConsentChangedEvent payload and PersonalisationConsent
// record, the Pricing-owned CouponFact, the Payments-owned StripeFeeFact,
// RefundRequestFact and POSSessionFact with its POSMethodTotal record, and the
// Supply-owned PurchaseOrderChangedEvent with its PurchaseOrderLine record,
// SupplierChangedEvent, ReplenishmentSettingChangedEvent and SearchFact;
// existing order, customer, catalogue, payment and refund payloads and
// NotificationPreferences only gain optional fields, the event type enum only
// gains values and the topic enum only gains search-events.
// V53.59 adds no exported type; OrderCreatedEvent and OrderFact only gain the
// optional subdivision_code, and the customer registered, profile-updated and
// status-changed payloads only gain the optional birth_month.
// V53.60 adds no exported type; the campaign Placement only gains the
// optional enabled flag.
// V53.61 adds the Supply-owned DepotReserveOrder record and the
// StockLocationReservePriority enum; StockLocation only gains the optional
// reserve_priority.
// V53.62 adds the Payments-owned PaymentCardDetails, PaymentFeeDetail,
// PaymentRiskAssessment and PaymentCardChecks records; Payment only gains the
// optional card, fee_details, available_on, risk, checks and receipt_url.
// V53.63 adds the Insights-owned contracts/insights/rankings package: the
// storefront RankingRow and RankingList, the "ranks" projection RanksRow and
// RanksList, and the per-category CategoryRankEntry and CategoryRankList.
// V53.64 adds the Orders-owned OrderDeliveryChangedEvent payload with its
// OrderDeliveryWindow record; the event type enum only gains
// order.delivery_changed.
// V53.66 adds the geography DeliveryDestinationScope and DeliveryDestination
// records; PromotionControls only gains the optional delivery_destination.
// V53.67 adds the Insights-owned AdPromotedApp and AdDraftPlatformObject
// records and the AdCampaignObjective, AdCampaignType, AdOptimizationGoal,
// AdBillingEvent, AdPlatformObjectKind and AdPlatformObjectOutcome leaf
// enums; AdDraftPlacement only gains optional creation settings and AdDraft
// only gains the optional platform_objects list.
// V53.68 adds the Pricing-owned OrderDiscountAdjustment and
// DiscountAdjustmentLineAllocation records; PriceSnapshot and Order only gain
// the optional discount_adjustments list.
// V53.69 adds the Supply-owned StockCountRequestRecord, StockCountRequestLine
// and StockCountRecord records and the StockCountRequestStatus,
// StockCountRequestLineOutcome and StockCountRecordSource leaf enums;
// SellingPromotionTerms only gains the optional promotion_units and
// promotion_total_price, and ProductContent only gains the optional video.
// V53.70 adds the Pricing-owned SellingPromotionTierTerms record;
// SellingPromotionTerms only gains the optional tiers and tier_mix_allowed.
// V53.71 adds the Notification-owned contracts/notification/link package
// (LinkTarget with the LinkTargetKind and LinkPageCode leaf enums) and the
// contracts/notification/message package (CustomerMessage, its summary,
// audience, order rule, delivery counts, run and summary, and history event,
// with the CustomerMessageStatus, AudienceGender, AudienceOrderMode,
// CustomerMessageRunKind, CustomerMessageRunScope, CustomerMessageRunStatus,
// CustomerMessageEventType and CustomerMessageField leaf enums), and the
// EmailTextLink and EmailProductsBlock template records with the
// EmailProductsSource leaf enum; PushNotification, EmailTemplateBlock and
// EmailBlockStyle only gain optional fields and EmailTemplateBlockKind only
// gains products.
// V53.72 adds the Notification-owned CustomerMessageAudienceGroup record and
// the MessageDeliveryFact and MessageEngagementFact payloads;
// CustomerMessageAudience only gains the optional groups and exclude lists,
// AudienceOrderMode only gains at_most and never, the event type enum only
// gains analytics.message_delivery_fact and analytics.message_engagement_fact,
// and the topic enum only gains notification-events.
// V53.73 adds no exported type: OrderItemFact, OrderFact, RefundItemFact,
// RefundFact and PaymentFact only gain optional revenue, refund-tax, reason
// and failure-category fields.
// V53.74 adds the Customers-owned RetailCustomerStaffVerification and
// RetailCustomerContactVerification records, the CustomerMergeOperation,
// CustomerMergePeerReceipt, CustomerMergePreview, CustomerMergePeerPreview,
// CustomerMergeRefusal, CustomerMergeConflict and CustomerMergeSubject
// records, the CustomerMergeStatus, CustomerMergePeerStatus,
// CustomerMergeService and CustomerMergeRefusalReason leaf enums and the
// CustomerMergedEvent payload; RetailCustomer and RetailCustomerLifecycle only
// gain optional fields and the event type enum only gains customer.merged.
// V53.76 adds the Orders-owned RateCost, RateDeliveryCost and
// RateTransferCost records, the Pricing-owned SellingPromotionGroupMode leaf
// enum, the Notification-owned EmailSocialLink and EmailDesign records and
// the EmailSocialPlatform, EmailImagePosition and EmailProductsLayout leaf
// enums; Rate, SellingPromotionTerms, EmailTemplateBlock and
// EmailProductsBlock only gain optional fields and EmailTemplateBlockKind
// only gains social_links and image_text.
// V53.77 adds the Notification-owned EmailTextStyle, EmailTextMark,
// EmailProductsStyles, EmailHeaderBar and EmailHeaderItem records and the
// EmailTextFont, EmailTextWeight and EmailHeaderItemKind leaf enums;
// EmailTemplateBlock, EmailBlockStyle and EmailProductsBlock only gain optional
// fields, EmailTemplateBlockKind only gains header_bar and EmailSocialPlatform
// only gains xiaohongshu and threads.
// V53.79 adds the Notification-owned AudienceCustomerGroup leaf enum;
// CustomerMessageAudience and CustomerMessageAudienceGroup only gain the
// optional customer_groups list.
// V53.86 adds the Customers-owned BitesPostPublishedEvent,
// BitesCommentCreatedEvent, BitesFollowCreatedEvent, BitesSaveAddedEvent,
// BitesShareOpenedEvent and BitesRecipePublishedEvent payloads, the
// Insights-owned BitesDailyViewThresholdReachedEvent payload in the new
// contracts/pubsub/insights package, and the Pricing-owned
// TaskRewardChangedEvent and UploadCreditGrantedEvent payloads with the
// TaskPeriod, TaskRewardKind and TaskRewardStatus leaf enums;
// PointLedgerReason only gains TASK and CHECK_IN, OrderStatusChangedEvent only
// gains the optional channel, and the topic enum only gains bites-events.
// V53.87 adds the Customers-owned BitesPostStatusChangedEvent payload and its
// BitesPostStatus leaf enum; the event type enum only gains
// bites.post_status_changed.
// V53.88 adds the Customers-owned CampaignCallToAction record; Campaign only
// gains the optional cover_target and call_to_action, Placement only gains the
// optional click_target (all reusing the notification LinkTarget), and
// BitesCommentCreatedEvent only gains the optional counts_for_tasks.
// V53.89 adds the Customers-owned BitesRecipeUpdatedEvent payload with its
// BitesRecipeStatus leaf enum, and the BitesReviewQueueCount record in the new
// contracts/customers/bites package; the event type enum only gains
// bites.recipe_updated.
// V53.90 adds the Supply-owned DeliveryFleetType leaf enum; DeliveryCompany and
// DeliveryCompanyRef only gain the optional fleet_type.
// V53.91 adds the Customers-owned BitesPostStatusCause and BitesReportReason
// leaf enums; BitesPostPublishedEvent only gains the optional topic_code and
// tag_codes, and BitesPostStatusChangedEvent the optional cause and
// violation_reason.
// V53.92 adds the Customers-owned BitesDeletionRequestDecidedEvent payload with
// its BitesDeletionRequestOutcome leaf enum; BitesPostStatusChangedEvent only
// gains the optional creator_customer_number, and the event type enum only
// gains bites.deletion_request_decided.
// V53.94 adds the Notification-owned InAppContent template record and the
// CustomerMessageChannelCounts, WordingVersion and WordingText message
// records; LocalizedNotificationContent only gains the optional in_app arm,
// CustomerMessage the optional channels and channel_contents,
// CustomerMessageDeliverySummary and CustomerMessageDeliveryRun the optional
// by_channel, and PublishedNotification the optional button_label.
// V53.95 adds the Orders-owned DeliveryCategory leaf enum, the Pricing-owned
// PointCampaignApplication ledger record and the PointsMultiplierMode leaf
// enum; OrderFact only gains the optional delivery_category,
// delivery_subdivision_code, placed_at, merchandise_discount_net and
// gift_card_count, PointLedgerEntry the optional point_campaign,
// WholesaleOrganisation the optional default_order_note, PostalCodeMatchMode
// only gains zone, and the supply, purchase, packing, cart and order records
// that carry one name only gain an optional list of names by language.
const exportedTypeManifestDigest = "5df89874eeec997c3b459b7c4b3c1ef83ece6f4be0e73f6a76f3e8028c5f9604"

func TestExportedTypesMatchModelManifest(t *testing.T) {
	modelPackageManifest = make(map[string]string, len(v33ModelPackageManifest))
	for packagePath, class := range v33ModelPackageManifest {
		modelPackageManifest[packagePath] = class
	}
	seenPackages := make(map[string]bool)
	var entries []string
	pkgRoot := sharedContractPkgRoot(t)
	contractsRoot := filepath.Join(pkgRoot, "contracts")
	err := filepath.WalkDir(contractsRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		packagePath := filepath.ToSlash(filepath.Dir(filepath.FromSlash(relativePkgPath(t, pkgRoot, path))))
		if packagePath == "." {
			return nil
		}
		class, classified := modelPackageManifest[packagePath]
		if !classified {
			t.Errorf("%s is not classified in the model manifest", packagePath)
			return nil
		}
		seenPackages[packagePath] = true

		fset := token.NewFileSet()
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		for _, decl := range file.Decls {
			general, ok := decl.(*ast.GenDecl)
			if !ok || general.Tok != token.TYPE {
				continue
			}
			for _, spec := range general.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if ok && typeSpec.Name.IsExported() {
					entries = append(entries, packagePath+"|"+class+"|"+typeSpec.Name.Name)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read model manifest: %v", err)
	}
	for packagePath := range modelPackageManifest {
		if !seenPackages[packagePath] {
			t.Errorf("manifest package %s has no production source", packagePath)
		}
	}
	sort.Strings(entries)
	sum := sha256.Sum256([]byte(strings.Join(entries, "\n")))
	got := hex.EncodeToString(sum[:])
	if got != exportedTypeManifestDigest {
		t.Fatalf("exported model manifest changed: got %s; classify the change and update the reviewed digest", got)
	}
}
