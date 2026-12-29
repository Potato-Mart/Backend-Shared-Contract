# Development Notes

Read [Git Workflow](git-workflow.md) for branches, PRs and checks, and [Package Boundaries](package-boundaries.md) for code ownership and dependency direction.

## Verification and versioning

Run `./scripts/powershell/Test-ReleaseAlignment.ps1` and `./scripts/powershell/Test-Contract.ps1` from the repository root. Tests run independently with `GOWORK=off`. Release metadata is declared in `go.mod`; module majors follow semantic versioning and published tags remain immutable. Consumers pin released versions in their own repositories.

## Optional and nullable fields

These rules apply to every reader of a contract record, including the POS, the storefronts and the apps.

- A field tagged `omitempty` can be **absent**. Its comment says what absence means; without one, read it as "the producer did not state it". Never read an absent amount, count or date as zero.
- A list tagged `omitempty` is left out when it is empty. A list without `omitempty` is always present but can be `null`. Treat absent, `null` and `[]` as the same empty list.
- Ignore fields and open string values you do not know, so an additive release cannot break a screen. Only a boundary that must refuse unknown input decodes strictly, and it needs the new contract version before a producer sends a new field.
- Stay strict about money. A money value that is present needs its currency and a whole `amount_minor`; refuse it otherwise instead of guessing.

| Field | Can be | Meaning |
| --- | --- | --- |
| `PromotionApplication.resolved_target_package_allocations` | absent | The mechanic recorded no per-package allocation, for example buy-one-get-one, add-on and bundle promotions. |
| `PromotionApplication.resolved_qualifier_sku_codes`, `resolved_target_sku_codes`, `resolved_terms`, `resolved_amounts` | absent | None recorded. Not a zero discount. |
| `PromotionApplication.names`, `display_messages`, `receipt_messages` | absent | The promotion has no such copy. |
| `PromotionApplication.promotion_revision`, `relation_id` | `0`, `""` | Always present, but a positive revision and a non-empty relation id are not guaranteed. Display code accepts them. |
| `AppliedPriceRule.rule_id`, `rule_revision` | absent | The rule has none. A `promotion:<promotion kind>` rule on an accepted quote always has both. |
| `PackageCompositionSnapshot.components` | `null` | An empty composition. Producers should send `[]`. |

## Event payload reference

This reference covers the catalogue, inventory, procurement, order and analytics payload set checked by the repository. Other payloads are defined alongside these under `pkg/contracts/pubsub`.

| # | Payload | Event type | Topic |
| --- | --- | --- | --- |
| 1 | `StockLocationAvailabilityChangedEvent` | `stock.location_availability_changed` | `stock-events` |
| 2 | `InventoryLotReceivedEvent` | `inventory.lot_received` | `stock-events` |
| 3 | `InventoryStockBucketChangedEvent` | `inventory.stock_bucket_changed` | `stock-events` |
| 4 | `InventoryPackageConvertedEvent` | `inventory.package_converted` | `stock-events` |
| 5 | `InventoryQualityAssessedEvent` | `inventory.quality_assessed` | `stock-events` |
| 6 | `InventoryReservationChangedEvent` | `inventory.reservation_changed` | `stock-events` |
| 7 | `StockStagingChangedEvent` | `inventory.staged` | `stock-events` |
| 8 | `InventorySaleCommittedEvent` | `inventory.sold` | `stock-events` |
| 9 | `InventoryDateMarkThresholdEvent` | `inventory.date_mark_threshold_reached` | `stock-events` |
| 10 | `OrderPaidEvent` | `order.paid` | `order-events` |
| 11 | `RefundCompletedEvent` | `refund.completed` | `refund-events` |
| 12 | `OrderFact` | `analytics.order_fact` | `order-events` |
| 13 | `RefundFact` | `analytics.refund_fact` | `refund-events` |
| 14 | `ProductSalesRollup` | `product.sales_performance_updated` | `product-stats` |
| 15 | `CatalogBaseCostChangedEvent` | `catalog.base_cost_changed` | `catalog-events` |
| 16 | `CatalogListingChangedEvent` | `catalog.listing_changed` | `catalog-events` |
| 17 | `OrderPackingProjection` | `fulfilment.packing_updated` | `fulfilment-events` |
| 18 | `StockRestockAlertTriggeredEvent` | `stock.restock_alert_triggered` | `stock-events` |
| 19 | `InventoryPOSSaleCommittedEvent` | `inventory.pos_sale_committed` | `stock-events` |
| 20 | `CatalogProductStatusChangedEvent` | `catalog.product_status_changed` | `catalog-events` |
| 21 | `PackingFact` | `analytics.packing_fact` | `fulfilment-events` |
| 22 | `PickingFact` | `analytics.picking_fact` | `order-events` |
| 23 | `MembershipTierChangedEvent` | `membership.tier_changed` | `storefront-events` |
| 24 | `CouponFact` | `analytics.coupon_fact` | `storefront-events` |
| 25 | `StripeFeeFact` | `analytics.stripe_fee_fact` | `payment-events` |
| 26 | `RefundRequestFact` | `analytics.refund_request_fact` | `refund-events` |
| 27 | `POSSessionFact` | `analytics.pos_session_fact` | `payment-events` |
| 28 | `SearchFact` | `analytics.search_fact` | `search-events` |
| 29 | `PurchaseOrderChangedEvent` | `procurement.purchase_order_changed` | `stock-events` |
| 30 | `SupplierChangedEvent` | `procurement.supplier_changed` | `stock-events` |
| 31 | `ReplenishmentSettingChangedEvent` | `procurement.replenishment_setting_changed` | `stock-events` |
| 32 | `OrderDeliveryChangedEvent` | `order.delivery_changed` | `order-events` |
| 33 | `MessageDeliveryFact` | `analytics.message_delivery_fact` | `notification-events` |
| 34 | `MessageEngagementFact` | `analytics.message_engagement_fact` | `notification-events` |
| 35 | `CustomerMergedEvent` | `customer.merged` | `customer-events` |
| 36 | `BitesPostPublishedEvent` | `bites.post_published` | `bites-events` |
| 37 | `BitesCommentCreatedEvent` | `bites.comment_created` | `bites-events` |
| 38 | `BitesFollowCreatedEvent` | `bites.follow_created` | `bites-events` |
| 39 | `BitesSaveAddedEvent` | `bites.save_added` | `bites-events` |
| 40 | `BitesShareOpenedEvent` | `bites.share_opened` | `bites-events` |
| 41 | `BitesRecipePublishedEvent` | `bites.recipe_published` | `bites-events` |
| 42 | `BitesDailyViewThresholdReachedEvent` | `bites.daily_view_threshold_reached` | `bites-events` |
| 43 | `TaskRewardChangedEvent` | `task.reward_changed` | `storefront-events` |
| 44 | `UploadCreditGrantedEvent` | `task.upload_credit_granted` | `storefront-events` |
| 45 | `BitesPostStatusChangedEvent` | `bites.post_status_changed` | `bites-events` |
| 46 | `BitesRecipeUpdatedEvent` | `bites.recipe_updated` | `bites-events` |
| 47 | `BitesDeletionRequestDecidedEvent` | `bites.deletion_request_decided` | `bites-events` |

## Release index

| Version | Release date | Type |
| --- | --- | --- |
| `v53.95.0` | 2026-12-29 | Minor |
| `v53.94.0` | 2026-12-21 | Minor |
| `v53.93.0` | 2026-12-21 | Minor |
| `v53.92.0` | 2026-12-19 | Minor |
| `v53.91.0` | 2026-12-19 | Minor |
| `v53.90.0` | 2026-12-19 | Minor |
| `v53.89.0` | 2026-12-19 | Minor |
| `v53.88.0` | 2026-12-18 | Minor |
| `v53.87.0` | 2026-12-17 | Minor |
| `v53.86.0` | 2026-12-17 | Minor |
| `v53.85.0` | 2026-12-14 | Minor |
| `v53.84.0` | 2026-12-14 | Minor |
| `v53.83.0` | 2026-12-13 | Minor |
| `v53.82.0` | 2026-12-13 | Minor |
| `v53.81.0` | 2026-12-13 | Minor |
| `v53.80.0` | 2026-12-13 | Minor |
| `v53.79.0` | 2026-12-11 | Minor |
| `v53.78.0` | 2026-12-11 | Minor |
| `v53.77.0` | 2026-12-11 | Minor |
| `v53.76.0` | 2026-12-10 | Minor |
| `v53.75.0` | 2026-12-10 | Minor |
| `v53.74.0` | 2026-12-10 | Minor |
| `v53.73.0` | 2026-12-10 | Minor |
| `v53.72.0` | 2026-12-10 | Minor |
| `v53.71.0` | 2026-12-09 | Minor |
| `v53.70.0` | 2026-12-09 | Minor |
| `v53.69.0` | 2026-12-08 | Minor |
| `v53.68.0` | 2026-12-08 | Minor |
| `v53.67.0` | 2026-12-08 | Minor |
| `v53.66.0` | 2026-12-08 | Minor |
| `v53.65.0` | 2026-12-08 | Minor |
| `v53.64.0` | 2026-12-07 | Minor |
| `v53.63.0` | 2026-12-07 | Minor |
| `v53.62.0` | 2026-12-06 | Minor |
| `v53.61.0` | 2026-12-04 | Minor |
| `v53.60.0` | 2026-12-03 | Minor |
| `v53.59.0` | 2026-11-30 | Minor |
| `v53.58.0` | 2026-11-30 | Minor |
| `v53.57.0` | 2026-11-30 | Minor |
| `v53.56.0` | 2026-11-30 | Minor |
| `v53.55.0` | 2026-11-28 | Minor |
| `v53.54.0` | 2026-11-27 | Minor |
| `v53.53.0` | 2026-11-26 | Minor |
| `v53.52.0` | 2026-11-25 | Minor |
| `v53.51.0` | 2026-11-25 | Minor |
| `v53.50.0` | 2026-11-24 | Minor |
| `v53.49.0` | 2026-11-21 | Minor |
| `v53.48.0` | 2026-11-21 | Minor |
| `v53.47.0` | 2026-11-20 | Minor |
| `v53.46.0` | 2026-11-20 | Minor |
| `v53.45.0` | 2026-11-20 | Minor |
| `v53.44.0` | 2026-11-20 | Minor |
| `v53.43.0` | 2026-11-19 | Minor |
| `v53.42.0` | 2026-11-19 | Minor |
| `v53.41.0` | 2026-11-17 | Minor |
| `v53.40.0` | 2026-11-17 | Minor |
| `v53.39.0` | 2026-11-16 | Minor |
| `v53.38.0` | 2026-11-15 | Minor |
| `v53.37.0` | 2026-11-15 | Minor |
| `v53.36.0` | 2026-11-14 | Minor |
| `v53.35.0` | 2026-11-13 | Minor |
| `v53.34.0` | 2026-11-13 | Minor |
| `v53.33.0` | 2026-11-13 | Minor |
| `v53.32.0` | 2026-11-12 | Minor |
| `v53.31.0` | 2026-11-11 | Minor |
| `v53.30.0` | 2026-11-11 | Minor |
| `v53.29.0` | 2026-11-10 | Minor |
| `v53.28.0` | 2026-11-09 | Minor |
| `v53.27.0` | 2026-11-09 | Minor |
| `v53.26.0` | 2026-11-07 | Minor |
| `v53.25.1` | 2026-11-07 | Patch |
| `v53.25.0` | 2026-11-07 | Minor |
| `v53.24.1` | 2026-11-07 | Patch |
| `v53.24.0` | 2026-11-06 | Minor |
| `v53.23.0` | 2026-11-06 | Minor |
| `v53.22.0` | 2026-11-06 | Minor |
| `v53.21.0` | 2026-11-06 | Minor |
| `v53.20.0` | 2026-11-05 | Minor |
| `v53.19.0` | 2026-11-03 | Minor |
| `v53.18.0` | 2026-11-03 | Minor |
| `v53.17.0` | 2026-11-01 | Minor |
| `v53.16.0` | 2026-11-01 | Minor |
| `v53.15.0` | 2026-11-01 | Minor |
| `v53.14.0` | 2026-11-01 | Minor |
| `v53.13.0` | 2026-11-01 | Minor |
| `v53.12.0` | 2026-11-01 | Minor |
| `v53.11.0` | 2026-11-01 | Minor |
| `v53.10.0` | 2026-11-01 | Minor |
| `v53.9.0` | 2026-11-01 | Minor |
| `v53.8.0` | 2026-10-30 | Minor |
| `v53.7.0` | 2026-10-30 | Minor |
| `v53.6.0` | 2026-10-30 | Minor |
| `v53.5.0` | 2026-10-30 | Minor |
| `v53.4.0` | 2026-10-30 | Minor |
| `v53.3.0` | 2026-10-30 | Minor |
| `v53.2.0` | 2026-10-30 | Minor |
| `v53.1.0` | 2026-10-30 | Minor |
| `v53.0.0` | 2026-10-30 | Major |
| `v52.0.0` | 2026-10-29 | Major |
| `v51.0.0` | 2026-10-29 | Major |
| `v50.0.0` | 2026-10-29 | Major |
| `v49.1.0` | 2026-10-29 | Minor |
| `v49.0.0` | 2026-10-29 | Major |
| `v48.0.1` | 2026-10-29 | Patch |
| `v48.0.0` | 2026-10-29 | Major |
| `v47.3.0` | 2026-10-29 | Minor |
| `v47.2.0` | 2026-10-29 | Minor |
| `v47.1.0` | 2026-10-29 | Minor |
| `v47.0.0` | 2026-10-29 | Major |
| `v46.0.1` | 2026-10-27 | Patch |
| `v46.0.0` | 2026-10-24 | Major |
| `v45.5.0` | 2026-10-22 | Minor |
| `v45.4.0` | 2026-10-21 | Minor |
| `v45.3.0` | 2026-10-20 | Minor |
| `v45.2.0` | 2026-10-14 | Minor |
| `v45.1.0` | 2026-10-14 | Minor |
| `v45.0.0` | 2026-10-14 | Major |
| `v44.1.0` | 2026-10-06 | Minor |
| `v44.0.0` | 2026-10-06 | Major |
| `v43.0.1` | 2026-10-06 | Patch |
| `v43.0.0` | 2026-10-06 | Major |
| `v42.0.1` | 2026-10-04 | Patch |
| `v42.0.0` | 2026-10-02 | Major |

## v53.95.0 (2026-12-29)

Shared fields for the revenue report, points campaigns, wholesale order notes and names in several languages, the zone postcode mode, and documentation of which fields can be empty (Potato-Mart/Backend-Shared-Contract#94, Potato-Mart/Backend-Shared-Contract#117, Potato-Mart/Backend-Shared-Contract#131, Potato-Mart/Backend-Shared-Contract#163, Potato-Mart/Backend-Orders#734, Potato-Mart/Backend-Insights#175, Potato-Mart/Backend-Customers#202, Potato-Mart/Backend-Pricing#574).

- **Revenue report fields (Orders).** `orders.OrderFact` gains five optional fields, appended last: `delivery_category` (new `shipping_enums.DeliveryCategory`: `pos`, `pickup`, `local`, `outsourced`), `delivery_subdivision_code` (the ISO 3166-2 state of the delivery address, never the depot's), `placed_at` (when the buyer placed the order), `merchandise_discount_net` (promotions, the merchandise coupon and manual discounts, before GST; special prices are not a discount) and `gift_card_count` (cards, not lines). Absent means the producer does not know the value, never zero; an explicit `0` is a real zero. The fact carries no code for a guest buyer, because `order-events` has several subscribers.
- **Points campaign on a ledger row (Pricing).** `ledger.PointLedgerEntry` gains the optional `point_campaign` (new `ledger.PointCampaignApplication`: `promotion_id`, `promotion_revision`, optional `names`, `mode`, and the decimal strings `tier_multiplier`, `campaign_multiplier` and `final_multiplier`), frozen on order-earning rows whose rate a points campaign changed. New `promotion_enums.PointsMultiplierMode`: `multiply_tier` (the default) and `campaign_only`.
- **Default order note (Customers).** `wholesale.WholesaleOrganisation` gains the optional `default_order_note`, at most 500 characters. In a write, absent keeps the stored note and an empty string clears it. It is personal data for staff only: it is not on `WholesaleOrganisationSummary` or any event, and must not be returned to the organisation's own buyers.
- **Names by language (Supply, Orders).** Optional lists of `localization.LocalizedName` beside the existing single names: `names` on `warehouse.Depot`, `warehouse.StockLocation` and `classification.Supplier`, `supplier_names` on `procurement.PurchaseOrder`, and `product_names` on `procurement.PurchaseOrderItem`, `procurement.PurchaseReceiptItem`, `fulfilment.PackingLine`, `fulfilment.PackingDiscrepancy`, `cart.CartItem`, `order.OrderItem`, `order.OrderLineSummary` and `orders.OrderEditedItemSnapshot`. The single name does not change and stays the fallback. A list holds at most one name per language; on a line it is a snapshot that a later rename does not rewrite. `party.PartyRef` is unchanged. No service fills the lists yet.
- **Zone postcode mode (Supply).** `courier_enums.PostalCodeMatchMode` gains `zone`, which Supply already stores and returns: the whole live shipping zone the area names, outside its exclusions.
- **Typed tier benefits deprecated (Pricing).** `membership.TierBenefit`, `membership.TierBenefitValue`, `membership_enums.TierBenefitKind` and `membership.MembershipTier.Benefits` are deprecated in their comments. Pricing serves benefits as an ordered list of plain strings and no service uses the typed shape. They stay until the next major version.
- **Documentation.** Comments and the new [Optional and nullable fields](#optional-and-nullable-fields) section say which promotion, price rule and package composition fields can be absent, zero or `null`.

The change is additive: no existing type, field or enum value is removed or changed, the module path stays `/v53`, and no data migration is required. A reader that rejects unknown fields needs this version before a producer sends a new one: Insights before Orders fills the new `OrderFact` fields, and Payments, which reads the whole order when it issues an invoice, before Orders fills `product_names` on order items. Customers also reads stored organisations strictly, so once a note is saved it cannot be rolled back to a build on an older contract.

## v53.94.0 (2026-12-21)

Customer messages on several channels at once, an in-app inbox channel with a banner and button, web links in push and inbox, and reusable message wording (Potato-Mart/Backend-Shared-Contract#233, Potato-Mart/Backend-Notification#194).

- **Several channels per message (Notification).** `message.CustomerMessage` gains the optional `channels` (the channels the message is sent on, each once, in order; the first is the primary) and `channel_contents` (one `template.NotificationContent` per channel, same order, each with its own `channel`). `channel` and `content` always equal the first channel, so readers that know one channel keep working. Messages saved before this release omit both and keep their one channel in `channel` and `content`. Channels are `push`, `in_app`, `email` and `sms`; Notification decides which combinations a topic allows.
- **In-app inbox content (Notification).** New `template.InAppContent` (`title`, `body`, optional `button_label`, `image` as `security.ObjectMedia`, `target` as `link.LinkTarget`, and `action_url`), carried as the new optional `in_app` arm of `template.LocalizedNotificationContent` when the content's `channel` is `in_app`. `image`, `target` and `action_url` are shared by every language; at most one of `target` and `action_url` is set. A `button_label` needs a link; without one, tapping the item opens the link. Notification owns the limits.
- **Inbox button (Notification).** `core.PublishedNotification`, the customer's inbox item, gains the optional `button_label`, next to the existing `image`. Its `action_url` may now be an absolute https URL on any topic.
- **Web links (Notification).** A `link.LinkTarget` of kind `web` (an absolute https URL) is now valid in push notifications and in-app inbox items as well as email. Push rejected web targets before.
- **Delivery by channel (Notification).** New `message.CustomerMessageChannelCounts` (`channel` plus the `sent_to`, `delivered`, `failed` and `skipped` counters). `message.CustomerMessageDeliverySummary` and `message.CustomerMessageDeliveryRun` gain the optional `by_channel`, in the message's channel order. The existing totals still count each recipient once. Summaries and runs written before this release omit it.
- **Wording versions (Notification).** New `message.WordingVersion` (`id`, `country_code`, `topic_code`, `name`, `texts`, audit fields) and `message.WordingText` (`language` with optional `push_title`, `push_body`, `inbox_title`, `inbox_body`, `inbox_button_label`, `sms_body` and `email_subject`): staff-saved versions of a topic's wording that staff import into a message's text. A version is never sent and is not a notification template. Notification owns the routes, limits, storage and authorization.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is required. Notification applies it first and keeps projecting older one-channel messages; Admin Web and the apps read the new fields after Notification returns them.

## v53.93.0 (2026-12-21)

Staff can order for a customer they just created, before the customer first signs in (Potato-Mart/Backend-Customers#316, Potato-Mart/Backend-Identity#287, Potato-Mart/Backend-Orders#722).

- **Reserved account id (Customers).** `customers.RetailCustomer` gains the optional `reserved_account_id`, an account id Customers reserves when staff create a profile without a sign-in (by hand, import, phone or POS phone-only registration). Orders uses it for staff orders while `account_id` is empty. It is not a sign-in: `account_id` and the other identity-link fields keep their meaning and stay empty until a login claims the profile. Identity creates the claiming account with the reserved id when it can, so the orders already placed belong to that account. The value never changes once set. It is empty on profiles created already linked and on profiles from older writers.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is required. Customers backfills existing staff-created profiles by hand. Identity and Orders read the field first, then Customers starts writing it.

## v53.92.0 (2026-12-19)

Telling a creator what staff decided about their Bites post (Potato-Mart/Backend-Notification#192).

- **Creator on status changes (Customers).** `customers.BitesPostStatusChangedEvent` gains the optional `creator_customer_number`, the post's creator, so Notification can tell the creator about a takedown, a restore or a removal by the content check. It is empty from older emitters. The event still names no other customer and no staff member, and carries no free text.
- **Deletion request decided (Customers).** New `bites.deletion_request_decided` v1 on `bites-events` (`customers.BitesDeletionRequestDecidedEvent`: `post_id`, `creator_customer_number`, `outcome` of `approved` or `rejected`, `occurred_at`). Customers sends it when staff decide a creator's request to delete their own post. Unlike `bites.post_status_changed`, it is sent for a rejection too while another review still keeps the post hidden. The aggregate ID is the post ID; the post ID and `occurred_at` are the dedupe key. `BitesDeletionRequestOutcome` is in `contracts/pubsub/customers/bites_enums`. It names no staff member and carries no reason text.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is needed. Each `bites-events` subscriber must acknowledge the new type if it does not use it. Customers sends the new field and event first, then Notification reads them.

## v53.91.0 (2026-12-19)

Topic and tags on published Bites posts, and why a post changed status, for the Bites refresh (Potato-Mart/Backend-Shared-Contract#229, Potato-Mart/Backend-Pricing#559).

- **Topic and tags (Customers).** `customers.BitesPostPublishedEvent` gains the optional `topic_code` (the post's Bites topic code) and `tag_codes` (its tag codes at publication, each once). Tags can include customer tags still pending staff approval; a consumer that needs approved tags only reads the tag status from Customers. The event still carries codes only, no title, description, caption or tag text. Posts from before topics send neither field. Edits after publication send no event, so a consumer that keeps topic or tags reads later changes from Customers.
- **Status cause (Customers).** `customers.BitesPostStatusChangedEvent` gains the optional `cause` (new `bites_enums.BitesPostStatusCause`): `customer_deletion_request` (staff approved the creator's own deletion request, `DELETED`), `staff_violation_takedown` (staff removed the post for breaking the posting rules, `HIDDEN` or `DELETED`), `staff_hidden` (hidden by staff without a violation finding), `staff_restored` (shown again by staff, `PUBLIC`), `reports_auto_hidden` (hidden by customer reports until review), `profile_hidden` and `profile_shown` (the post followed its creator's profile) and `content_check` (changed by the automatic content check). An empty cause means the emitter predates this release or knew none; consumers infer nothing from it and treat an unknown cause the same way.
- **Violation reason (Customers).** The status event also gains the optional `violation_reason` (new `bites_enums.BitesReportReason`), set only with `staff_violation_takedown`. The same enum is the reason a customer gives when reporting a post, comment or creator: `unrelated_to_food`, `privacy_violation`, `copyright_infringement`, `ads_or_promotion`, `low_effort_or_inaccurate_recipe` and `other`. Clients show their own localized labels. The event still names no customer or staff member and carries no free text such as a report note.
- **Star Points (Pricing).** Pricing reverses a post's publication award only on `staff_violation_takedown`; `customer_deletion_request` and every other cause keep the points, and an event without a cause changes nothing.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is needed. Posting-restriction and other error codes stay in Customers. Pricing applies it first, then Customers starts sending the new fields.

## v53.90.0 (2026-12-19)

Own fleet or outsourced courier for each delivery company, so Orders can count outsourced deliveries by the courier (Potato-Mart/Backend-Orders#716).

- **Fleet type (Supply).** New `courier_enums.DeliveryFleetType` with `own_fleet` (our own drivers, local delivery) and `outsourced` (an external courier). `courier.DeliveryCompany` gains the optional `fleet_type`. An empty value means the type was never set and reads as `own_fleet`, which is how every company was treated before this release. Supply validates the value on its staff delivery company create and update requests and returns the effective value on its reads.
- **Frozen fleet type (Orders).** `courier.DeliveryCompanyRef` gains the optional `fleet_type`, so `shipping.DeliverySelection.delivery_company` (and the slot, schedule and booking snapshots that reuse the reference) can freeze the company's type at checkout. It is set only when the company had an explicit type. An empty value on a snapshot means nothing was frozen, not `own_fleet`: readers classify such a snapshot by the company's current type from Supply, where an unset type reads as `own_fleet`.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is needed. Older orders keep their snapshots without `fleet_type`. Supply applies it first; Orders applies it after Supply returns the field.

## v53.89.0 (2026-12-19)

Current recipe ingredients for the recipe shopping task (Potato-Mart/Backend-Pricing#553) and the count of Bites items waiting for review (Potato-Mart/Frontend-Admin-Web#1332).

- **Recipe updates (Customers).** New `bites.recipe_updated` v1 on `bites-events` (`customers.BitesRecipeUpdatedEvent`: `recipe_id`, `revision`, `status` of `PUBLIC` or `UNPUBLISHED`, `sku_codes`, `campaign_codes`, `occurred_at`) with the whole current state of a recipe that has been public at least once. Customers sends it on every publication (the first one too, next to `bites.recipe_published`), on every change, public or not, and when the recipe is unpublished. A recipe that was never public sends nothing, and only such a recipe can be deleted. The aggregate ID is the recipe ID; `revision` grows with every change, so the recipe ID and `revision` are the dedupe key, and consumers keep the event with the highest `revision` because events can arrive in any order. `sku_codes` is always present and is the complete ingredient list, each product once; it replaces any list held before, including the one from `bites.recipe_published`. Consumers treat any status other than `PUBLIC` as not shown. Recipes are not scoped to a market. `BitesRecipeStatus` is in `contracts/pubsub/customers/bites_enums`. The event names no customer or staff member and carries no recipe text. Orders still records no link from an order to a recipe, so a consumer matches an order's products against the current ingredient lists.
- **Review queue count (Customers).** New `bites.BitesReviewQueueCount` (new package `contracts/customers/bites`: `total`, `flagged`, `reported`), the response of Customers' staff read `GET /v1/bites/moderation/count`. It counts exactly what the moderation queue lists when no state is asked for: items stopped by the content check (`flagged`) and items hidden after reports (`reported`), across posts, comments and every profile part. `total` is their sum.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is needed. Each `bites-events` subscriber must acknowledge the new type if it does not use it. Pricing applies it. Recipes changed before Customers sends the event are known to consumers only from `bites.recipe_published` until their next change or publication.

## v53.88.0 (2026-12-18)

Campaign click targets (Potato-Mart/Backend-Customers#278) and the comment task flag for Bites (Potato-Mart/Backend-Pricing#553).

- **Campaign click targets (Customers).** `campaign.Campaign` gains the optional `cover_target` (where a tap on the cover artwork goes) and `call_to_action` (`campaign.CampaignCallToAction`: `label`, a localised name per language, and `target`, the button on the campaign page); `campaign.Placement` gains the optional `click_target` (where a tap on that placement goes). Every target is the existing `notification/link.LinkTarget` (`kind`, `ref`, `page_code`, `url`) that Notification's customer messages use, so the web and the apps resolve one format: `campaign`, `promotion`, `coupon`, `brand`, `product`, `selection`, `page` (a category is `page_code` `category` with the category key in `ref`) and `web`. Absent targets keep today's behaviour: the tap opens the campaign page. One target serves the web and the apps. Web targets are https only and limited to the hosts Customers allows, checked when the campaign is saved. A target that stops working (an archived or ended campaign, an ended promotion or coupon, a product no longer sold) does not block saving or publishing; Customers leaves it out of its storefront reads and the tap opens the campaign page. The POS customer display read never carries targets.
- **Comment task flag (Customers).** `customers.BitesCommentCreatedEvent` gains the optional `counts_for_tasks`: true when the comment text, trimmed of surrounding whitespace, has 5 or more Unicode characters and is not only emoji, punctuation or whitespace; false otherwise. The event still never carries the text. Nil means an older emitter, and consumers treat it as counting, as before.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is needed. Clients that do not know the new fields ignore them; old app versions keep opening the campaign page.

## v53.87.0 (2026-12-17)

Hidden and deleted Bites posts (Potato-Mart/Backend-Shared-Contract#223), so that Insights can take them out of its rankings.

- **Post status (Customers).** New `bites.post_status_changed` v1 on `bites-events` (`customers.BitesPostStatusChangedEvent`: `post_id`, `status` of `PUBLIC`, `HIDDEN` or `DELETED`, `occurred_at`), published when a published post is hidden, shown again or deleted. The aggregate ID is the post ID. The first publication stays `bites.post_published`. Consumers stop showing any post that is not `PUBLIC`, treat an unknown status as `HIDDEN` and keep the status with the latest `occurred_at`; `DELETED` is final. The event names no customer and gives no reason. `BitesPostStatus` is in the new leaf package `contracts/pubsub/customers/bites_enums`.
- **Recipes.** There is no such event for recipes: no service keeps a list of published recipes outside Customers, so none has to remove one.

The change is additive: no existing type, field or enum value changes, the module path stays `/v53`, and no data migration is needed. Each `bites-events` subscriber must acknowledge the new type if it does not use it. Insights applies it.

## v53.86.0 (2026-12-17)

Shared types for Bites (食光): point reasons, Bites events, task reward events and the order channel on status changes (Potato-Mart/Backend-Shared-Contract#223). Bites ships switched off, so no service publishes the new events yet.

- **Point reasons (Pricing).** `wallet_enums.PointLedgerReason` gains `TASK` (a completed task, milestone or full-day bonus) and `CHECK_IN` (a daily check-in). Both are ordinary membership points in the existing ledger. Check-in points written before this version carry `MANUAL` and are not rewritten.
- **Bites topic (Customers).** New topic `bites-events`, for facts about the Bites family. Customers publishes six v1 facts on it, and none carries a caption, comment text, nickname, photo address or contact detail: `bites.post_published` (`BitesPostPublishedEvent`: `post_id`, `creator_customer_number`, `sku_codes`, `locale`, `market_code`, `country_code`), `bites.comment_created` (`BitesCommentCreatedEvent`: `comment_id`, `post_id`, `post_creator_customer_number`, `author_customer_number` and, for a reply, `parent_comment_id` and `parent_author_customer_number`), `bites.follow_created` (`BitesFollowCreatedEvent`: `follower_customer_number`, `creator_customer_number`), `bites.save_added` (`BitesSaveAddedEvent`: `customer_number`, `post_id` or `recipe_id`, `creator_customer_number`), `bites.share_opened` (`BitesShareOpenedEvent`: `share_id`, `sharer_customer_number`, `post_id` or `recipe_id`, `creator_customer_number`, `open_count`, `total_open_count`) and `bites.recipe_published` (`BitesRecipePublishedEvent`: `recipe_id`, `sku_codes`, `campaign_codes`). Each has `occurred_at`. Share opens are aggregated per link, not one event per open.
- **Daily view threshold (Insights).** New `bites.daily_view_threshold_reached` v1 on `bites-events` (`insights.BitesDailyViewThresholdReachedEvent`, new package `contracts/pubsub/insights`: `customer_number`, `business_date`, `threshold`, `view_count`, `occurred_at`). Customer, business date and threshold are the dedupe key. It uses `bites-events` because topics are scoped by aggregate family, not by publisher, as Notification's and Pricing's facts on `customer-events` already show, and because Pricing, its only consumer, subscribes to that topic for the other task facts. The Insights publisher identity needs a publish grant on the topic.
- **Task rewards (Pricing).** New `task.reward_changed` v1 (`TaskRewardChangedEvent`: `award_id`, `customer_number`, `task_id` or `milestone_id`, `task_names`, `period` of `DAILY`, `WEEKLY` or `MONTHLY`, `period_key`, `status` of `READY` or `PAID`, `reward_kind` of `POINTS`, `COUPON` or `UPLOAD_CREDIT`, `reward_quantity`, `coupon_code`, `occurred_at`) and `task.upload_credit_granted` v1 (`UploadCreditGrantedEvent`: `award_id`, `customer_number`, `credits`, `occurred_at`), both on `storefront-events`. `award_id` is deterministic, so a retry repeats the same ID: Notification dedupes on `award_id` and `status`, and Customers adds the credits once per `award_id`. The enums are in the new leaf package `contracts/pubsub/pricing/task_enums`.
- **Order channel (Orders).** `orders.OrderStatusChangedEvent` gains optional `channel` (`commerce_enums.OrderType`, as on `order.paid`), so a consumer can ignore imported orders. Empty means the publisher did not state it. Orders fills it in a later release.

Notification topic codes are open strings owned by Notification, so none is added here.

The change is additive: no existing field, JSON name, enum value or event version changes, the module path stays `/v53`, and no data migration is needed. Consumers that reject unknown event types on `storefront-events` (Customers, Notification, Pricing) must acknowledge or handle the two `task.*` events before Pricing publishes them, every `bites-events` subscriber must acknowledge the types it does not use, and an `order-events` consumer that rejects unknown fields must take this version before Orders sets `channel`.

## v53.85.0 (2026-12-14)

Delivery fees waived by a coupon (owner decision 2026-12-14: a coupon that waives the delivery fee waives it on the order and is not a payment).

- **Shipping discount (Orders).** `order.Order` gains `shipping_discount_amount` (`money.Money`), the part of `shipping_amount` waived by a delivery coupon, and optional `shipping_discount_coupon_code`, the coupon that waived it. `shipping_amount` stays the gross delivery fee. `total` is now documented as merchandise after discounts, plus `shipping_amount` less `shipping_discount_amount`, plus applicable tax, tip and surcharge. The waiver is not a tender and never appears in gift-card, point or tender-plan redemptions. No GST is charged on the waived part of the fee. `shipping_discount_amount` is a zero amount and `shipping_discount_coupon_code` is omitted when no fee was waived.
- **Existing orders.** Orders created before this version are left unchanged: they decode with a zero `shipping_discount_amount` and no code, and may carry a delivery coupon as an order-level tender instead. Readers must not re-derive a waiver for them.

The change is additive: the module path stays `/v53` and no data migration is needed. `shipping_discount_amount` is always present in newly encoded orders (a zero amount when nothing was waived), so a consumer that decodes orders with unknown fields rejected must adopt this version before Orders writes it. Orders sets the fields; Payments, Notification, Insights and other order readers that compute or show the fee should subtract `shipping_discount_amount` from `shipping_amount`. Every other service may bump without code changes.

## v53.84.0 (2026-12-14)

The buyer's name and phone on receipts (pickup orders without a billing address, Potato-Mart/Backend-Orders#685).

- **Buyer contact (Payments).** `receipt.ReceiptSnapshot` gains optional `buyer_contact`, a `party.Recipient` with the buyer's `name` and `phone` as printed on the receipt. Payments freezes it from the order's customer, the phone falling back to the billing contact, and never sets its `email`. It is omitted when the sale has no known buyer name or phone (for example an anonymous POS sale). It is separate from `buyer`, which stays the tax-invoice legal identity; a pickup order with no billing address may now carry a `buyer` whose `name` is the customer's name and which has no `address`.

The change is additive: the new field is omitted when empty, existing receipts encode and decode unchanged and no data migration is needed. Consumers that decode receipts strictly (Notification) must adopt this version before Payments sends it.

## v53.83.0 (2026-12-13)

The source's sign-in on a customer merge (staff merge that also moves logins).

- **Source sign-in (Customers).** `retail.CustomerMergeSubject` and `retail.CustomerMergeOperation` gain optional `source_account_id` and `source_user_id`, the source customer's Identity sign-in beside the target's `target_account_id` and `target_user_id`. Customers sends them when staff merge a source that holds a sign-in, so each peer can re-key what it holds under the source's account or user (Orders' `customer.id`, Supply's favourite lists) onto the target's. Both are omitted when the source has no sign-in, and a peer that predates them merges by customer number only.

The change is additive: the new fields are omitted when empty, existing subjects and operations encode and decode unchanged and no data migration is needed. A peer that rejects unknown request fields must adopt this version before Customers sends them.

## v53.82.0 (2026-12-13)

Coupon names on carts and orders, and more customer merge peers (mobile-apps review, 13 Dec).

- **Coupon names (Orders, Pricing).** `cart.Cart`, `order.Order` and `reservation.CouponBenefitReservation` gain optional `coupon_names` (`[]localization.LocalizedName`, the same shape as `CouponContent.names`) beside `coupon_code`. Orders copies the names from Pricing when the order is placed, so a later rename or deletion of the coupon does not change the receipt, as `PromotionSaving.names` already does for promotions. Customer apps show the name and never the code; an order placed before this version has no names, and readers fall back to the benefit text.
- **Coupon facts (Pricing).** `CouponFact` gains optional `coupon_names`, the coupon's names when the fact occurred. `analytics.coupon_fact` stays at version 1.
- **Customer merge peers (Customers).** `CustomerMergeService` gains `identity`, `supply` and `notification`, so the staff merge saga can name the peers that will move sign-in bindings, favourites and notification preferences. No service sends them yet.
- **Documentation.** `coupon.Coupon` no longer says customers enter a code at checkout: coupons are held in the wallet, and the code is an internal key that customer apps never display.

The change is additive: the new fields are omitted when empty, existing records encode and decode unchanged and no data migration is needed. A reader that validates `CustomerMergeService` accepts the new values only after it bumps. Orders adopts this version; every other service may bump without code changes.

## v53.81.0 (2026-12-13)

Multi-asset copy for Google ads (Potato-Mart/Backend-Insights#129).

- **Headline and description variants (Insights).** `ads.AdCopy` gains optional `headlines` and `descriptions`, the further variants a Google ad rotates after `headline` and `description`: a Performance Max asset group shows `headline` then `headlines`, and `description` then `descriptions`, and so may a responsive display ad. They are empty for a format with one slot each. `long_headline` and `business_name` already existed and map onto the asset group's slots of the same names.
- **Logos (Insights).** `ads.AdCreative` gains optional `logo_media_codes`, square logo images from the media library for a Google ad: a Performance Max asset group requires at least one, and a responsive display ad uses them instead of a square image doubling as the logo. The marketing images stay in `media_codes`.
- **Documentation.** `AdDraftPlacement` now says what `campaign_id` means on a new placement (only the ad set is created, in an existing campaign) and that a Performance Max campaign holds one asset group per copy language; `AdDraft.platform_ad_id` names the first asset group for a Performance Max draft.

The change is additive: the new fields are omitted when empty, existing drafts encode and decode unchanged and no data migration is needed. Insights adopts this version; every other service may bump without code changes.

## v53.80.0 (2026-12-13)

Hand-picked customer lists and SMS in customer message audiences (Potato-Mart/Backend-Notification#139).

- **Customer lists (Notification).** `message.CustomerMessageAudience` and `message.CustomerMessageAudienceGroup` gain optional `customer_list_id`, the opaque id of a customer list Notification stores (customer numbers staff pasted or uploaded). Empty applies no list rule; otherwise the customer must be on the list, on top of the group's other rules, and in an exclude group the listed customers are left out. When `groups` is set, the audience's flat `customer_list_id` must be empty, like its other flat fields. List members are still active retail customers in the message's country and markets, and consent and contact details still decide who can receive the message. Notification owns the list routes, storage and limits.
- **SMS (Notification).** `message.CustomerMessage.Channel` may now be `sms` as well as `push` or `email`; the field type is unchanged (`notification_enums.NotificationChannel`), only its documented values widen.

The change is additive: `customer_list_id` is omitted when empty, saved audiences keep their exact JSON and no data migration is needed. Notification adopts this version; every other service may bump without code changes.

## v53.79.0 (2026-12-11)

Customer groups in customer message audiences.

- **Customer groups (Notification).** New leaf enum `message_enums.AudienceCustomerGroup`: `new`, `regular`, `loyal`, `slipping`, `lost`. `message.CustomerMessageAudience` and `message.CustomerMessageAudienceGroup` gain optional `customer_groups`, a list of them. Empty means every customer; otherwise the customer must be in one of the listed groups, on top of the group's other rules. When `groups` is set, the audience's flat `customer_groups` must be empty, like its other flat fields. Insights decides which group a customer is in from their orders: a customer with a counted order is in exactly one group, and a customer with none is in no group, so any `customer_groups` rule leaves them out. Notification validates the rule and asks Insights when it resolves the audience.

The change is additive: `customer_groups` is omitted when empty, saved audiences keep their exact JSON and no data migration is needed. Notification adopts this version; every other service may bump without code changes.

## v53.78.0 (2026-12-11)

Header bars on more than one line (Potato-Mart/Backend-Shared-Contract#214).

- **Header bar (Notification).** `template.EmailHeaderItem` gains optional `new_line`: the item starts a new line of its header bar. It is layout, shared by every language, and has no effect on the first item.

The change is additive: `new_line` is omitted when false, stored documents keep their exact JSON and no data migration is needed. Notification adopts this version; every other service may bump without code changes.

## v53.77.0 (2026-12-11)

Text styles, section colours, header bars and more social icons in customer emails.

- **Text styles (Notification).** New `template.EmailTextStyle`: optional `font_family` (new leaf enum `template_enums.EmailTextFont`: `arial`, `georgia`, `verdana`, `trebuchet`, `courier`), `font_size` (10 to 48 pixels), `weight` (new leaf enum `template_enums.EmailTextWeight`: `thin`, `regular`, `bold`), `italic`, `underline`, `color` and `highlight` (both `#RRGGBB`). `italic` and `underline` distinguish absent from `false`, so a word can switch off what its block switches on. `template.EmailBlockStyle` gains optional `text` (the style of the whole block's text) and `section_color` (`#RRGGBB` background behind the block, any editable block kind).
- **Styled words (Notification).** `template.EmailTemplateBlock` gains optional `text_marks` (`template.EmailTextMark`: `id`, `style`). A `[words]{n}` marker now names an entry in `links`, in `text_marks`, or in both, and ids run from 1 to 60 (was 1 to 20). `text_marks` applies to the text of heading, paragraph, button and image_text blocks; `links` still applies to paragraph and image_text text only.
- **Product card styles (Notification).** `template.EmailProductsBlock` gains optional `styles` (`template.EmailProductsStyles`: `brand`, `name`, `price`, `link`).
- **Header bar (Notification).** `template_enums.EmailTemplateBlockKind` gains `header_bar`, and `template.EmailTemplateBlock` gains optional `header` (`template.EmailHeaderBar`: up to 8 `items` and an optional `gap` of 0 to 64 pixels, absent meaning 24). Each `template.EmailHeaderItem` has an `id`, a `kind` (new leaf enum `template_enums.EmailHeaderItemKind`: `text`, `link`, `button`), a `label` (the only translated field), and optional `target`, `style` and `background_color` (buttons only).
- **Social icons (Notification).** `template_enums.EmailSocialPlatform` gains `xiaohongshu` and `threads`.

The change is additive: every new field is omitted when empty, documents that use none of them keep their exact JSON and no data migration is needed. Notification adopts this version; every other service may bump without code changes.

## v53.76.0 (2026-12-10)

Carrier cost on shipping rates, quantity-deal group mode, and new customer email blocks and designs (Potato-Mart/Backend-Shared-Contract#206, Potato-Mart/Backend-Supply#781, Potato-Mart/Backend-Notification#148).

- **Rate cost (Orders).** `shipping.Rate` gains optional `cost` (`shipping.RateCost`): what the carrier charges Potato Mart for one delivery on the rate. `delivery` (`shipping.RateDeliveryCost`: `base_fee`, `included_boxes`, `extra_box_fee`) costs `base_fee + max(0, boxes - included_boxes) * extra_box_fee`; `transfer` (`shipping.RateTransferCost`: `per_box_fee`, `fuel_levy_basis_points`) costs `boxes * per_box_fee * (1 + fuel_levy_basis_points / 10000)`. Both parts are optional and add up. Amounts exclude GST, are nonnegative and use the currency of the rate's `price`; `included_boxes` is at least 1 and the fuel levy is 0 to 10000 basis points. The cost is staff-only: owning services clear it from checkout, storefront and other public projections. The JSON matches Orders' current staff rate read; Orders keeps validation and the calculation. A rate without a cost marshals exactly as before.
- **Quantity-deal group mode (Pricing, Supply).** New leaf enum `pricebook_enums.SellingPromotionGroupMode` (`mixed`, `same_product`). `pricebook.SellingPromotionTerms` gains optional `group_mode`, set on `quantity_discount` deals: `mixed` pools every product the deal names, `same_product` counts each product on its own. Absent means unknown, and consumers keep today's mixed wording for it, so a publisher that has not filled it yet never turns a mix-and-match deal into "buy N" on a shelf label.
- **Email blocks (Notification).** `template_enums.EmailTemplateBlockKind` gains `social_links` and `image_text`. `template.EmailTemplateBlock` gains `social_links` (1 to 8 `template.EmailSocialLink` entries of `platform` and `url`, each platform at most once; new leaf enum `template_enums.EmailSocialPlatform`: `facebook`, `instagram`, `tiktok`, `youtube`, `x`, `linkedin`), `heading`, `button_text` and `image_position` (new leaf enum `template_enums.EmailImagePosition`: `left`, `right`; absent means left). An `image_text` block reuses `media` and `alt_text` for its image, `text` (with optional paragraph `links`) for its body and `target` for its optional button, which also links the image; `button_text` requires `target`. `template.EmailProductsBlock` gains optional `layout` (new leaf enum `template_enums.EmailProductsLayout`: `grid`, `alternating`; absent means grid); an alternating block shows one product per row with images on alternate sides and leaves `columns` at 0.
- **Email designs (Notification).** New `message.EmailDesign` (`id`, `country_code`, `name`, `content` and audit fields): a reusable email layout, with the same `template.NotificationContent` shape as an email customer message, that staff start a new message from. It is separate from notification templates and is never sent. Its routes, validation and storage stay in Notification.

The change is additive: every new field is omitted when empty, stored records keep their shape and no data migration is needed. Orders, Pricing, Supply and Notification adopt this version; every other service may bump without code changes.

## v53.75.0 (2026-12-10)

Customer messages drafted from a campaign (Potato-Mart/Backend-Shared-Contract#209, Potato-Mart/Backend-Notification#151).

- **Source campaign (Notification).** `message.CustomerMessage` and `message.CustomerMessageSummary` gain optional `source_campaign_code`: the Customers campaign code a message was drafted from when staff start an email from a campaign. It is omitted when empty and never changes who receives the message. The draft request body, its route and the list filter stay in Notification.

The change is additive: stored messages keep their shape and no data migration is needed. Notification adopts this version; every other service may bump without code changes.

## v53.74.0 (2026-12-10)

Staff contact verification and retail customer merge (Potato-Mart/Backend-Customers#248, Potato-Mart/Backend-Customers#247).

- **Staff verification (Customers).** `retail.RetailCustomer` gains optional `staff_verification` (`RetailCustomerStaffVerification`), with `email` and `phone` each a `RetailCustomerContactVerification`: `value` (the exact email or phone confirmed), `verified_at`, `verified_by` (staff user ID), `verified_by_email`, `reason` (at most 500 characters) and `request_id`, all omitted when empty. It is for customers without an Identity sign-in; Customers clears an entry when that contact changes. At claim time Customers passes the confirmed value and time to Identity in its own claim calls, and Identity marks its user verified only when the claimed contact equals `value`.
- **Merge records (Customers).** `retail.CustomerMergeOperation` records folding a source customer into a target: `id`, `source_customer_number`, `target_customer_number`, optional `target_account_id` and `target_user_id`, `status` (`CustomerMergeStatus`: `pending`, `fenced`, `applying`, `completed`, `failed`), `receipts` (one `CustomerMergePeerReceipt` per service), `actor`, `reason`, `request_id`, `failure_reason`, `created_at`, `updated_at` and `completed_at`. A completed merge is irreversible.
- **Preview.** `retail.CustomerMergePreview` carries `can_merge`, `refusals` (`CustomerMergeRefusal`: `service`, `reason`, `detail`), `services` (each a `CustomerMergePeerPreview` with `refusals`, `counts` and `conflicts`), `conflicts` (`CustomerMergeConflict`) and `previewed_at`. `CustomerMergeRefusalReason` is the stable snake_case refusal code; only the target may hold an Identity sign-in.
- **Peers (Orders, Pricing, Payments).** `retail.CustomerMergeSubject` (`merge_operation_id`, source and target customer numbers, `target_account_id`, `target_user_id`, `actor`) is what each peer previews or applies; `CustomerMergePeerReceipt` (`service`, `merge_operation_id`, `status` of `pending`, `applied` or `failed`, `applied_at`, `counts`, `error_reason`) is its outcome. Each peer applies once per `merge_operation_id`. `CustomerMergeService` names `customers`, `orders`, `pricing` and `payments`. Routes, request bodies and service scopes stay in each service.
- **Lifecycle and event.** `retail.RetailCustomerLifecycle` gains optional `merged_into` (the target customer number) and `merged_at`; a merged source is `CLOSED` with `closed_reason` `merged`. Customers publishes `customers.CustomerMergedEvent` (`merge_operation_id`, `source_customer_number`, `target_customer_number`, `occurred_at`) as `customer.merged` v1 on `customer-events`.

The change is additive: every new member on existing records is omitted when empty, so stored customers keep their shape and no data migration is needed. Customers, Orders, Pricing, Payments and Identity adopt this version; every other service may bump without code changes.

## v53.73.0 (2026-12-10)

Net revenue, refund and payment-failure analytics members. Net revenue is merchandise value before GST, after every discount, less refunds before GST; delivery is reported apart, as charged, and gift card sales are not revenue.

- **Order facts (Orders).** `sales.OrderItemFact` gains `net_amount` (the line before GST, after the discounts inside the line), `tax_amount` (the GST on it, so `gross` = `net_amount` + `tax_amount`), `order_discount_net` (the line's share before GST of an order-level discount collected outside the line amounts, the merchandise coupon) and `gift_card` (a gift card sold on the order). `orders.OrderFact` gains `shipping_amount` (the delivery fee as charged, GST included; no delivery GST is computed).
- **Refund facts (Payments).** `payments.RefundFact` gains `reason_code`, `merchandise_net` and `merchandise_tax` (the merchandise part of `amount` before GST and its GST), `shipping_amount` (the delivery part, as charged), `tax_evidence` (`line_apportioned`, from the refunded lines' frozen tax, or `unapportioned` for an amount-only refund, which leaves `merchandise_net` absent), `gift_card_sale`, `channel` and `buyer_type`. `sales.RefundItemFact` gains `amount_ex_tax` and `tax_amount`.
- **Payment facts (Payments).** `payments.PaymentFact` gains `failure_category` on failed payments (`declined`, `insufficient_funds`, `authentication_failed`, `expired_card`, `incorrect_details`, `processing_error`).

The change is additive: every new member is omitted when empty, so stored facts keep their content hash, `analytics.order_fact`, `analytics.refund_fact` and `analytics.payment_fact` keep their event versions, and no data migration is needed. Insights decodes these facts strictly, so Insights takes this version before Orders or Payments publish the new members. Orders, Payments and Insights adopt this version; every other service may bump without code changes.

## v53.72.0 (2026-12-10)

Customer message audience groups and message delivery and engagement facts.

- **Audience groups (Notification).** `message.CustomerMessageAudience` gains `groups` and `exclude`, each a list of the new `message.CustomerMessageAudienceGroup` (`states`, `gender`, `include_unset_gender`, `orders`, with the same meaning and JSON names as the audience's flat fields). A customer is included when they match any include group, where every rule inside one group must match, and a customer who matches any exclude group is left out: exclusion wins. An audience has at most 10 include and 10 exclude groups. When `groups` is empty the flat fields form the single include group, so saved audiences keep their meaning; when `groups` is set the flat fields hold their zero or `any` value and are ignored. Consent and contact filtering then apply as before. Notification enforces the limits and resolves the groups.
- **Order modes (Notification).** `AudienceOrderMode` gains `at_most` (at most `min_count` orders in `[from, to)`, including none) and `never` (no orders in `[from, to)`, `min_count` empty).
- **New topic.** `routing.EventTopicNotificationEvents` (`notification-events`): Notification publishes per-message delivery and engagement facts for Insights and the raw archive.
- **Message facts (Notification).** New `analytics.message_delivery_fact` v1 (`MessageDeliveryFact`: `fact_id`, `country_code`, `message_code`, `run_id`, `recipient_key`, `channel` of `email` or `push`, `outcome` of `sent`, `failed`, `skipped`, `delivered`, `bounced`, `dropped` or `complained`, `reason`, `fact_occurred_at`) and `analytics.message_engagement_fact` v1 (`MessageEngagementFact`: `fact_id`, `country_code`, `message_code`, `run_id`, `recipient_key`, `channel`, `kind` of `open`, `click` or `unsubscribe`, `block_id`, `block_type`, `link_index`, `target_host`, `bot_suspected`, `user_agent_class`, `fact_occurred_at`), both on `notification-events`. `recipient_key` is an HMAC of Notification's recipient row id: pseudonymous, never a customer number, email address or user id. `bot_suspected` marks machine opens and clicks, such as mail privacy prefetch and link scanners, which consumers count separately. The same `fact_id` always carries the same content.

The change is additive: every new field on an existing model is omitted when empty, existing audiences and events encode and decode unchanged, and no data migration is needed. Services that validate with `IsValid` reject the new event types, topic and order modes until they take this version, so Insights takes it before Notification publishes the new facts. Notification and Insights adopt this version; every other service may bump without code changes.

## v53.71.0 (2026-12-09)

Customer messaging authoring. New Notification-owned package `contracts/notification/link` defines `LinkTarget`, a typed destination that each client resolves to its own route: `kind` (`LinkTargetKind`: `campaign`, `promotion`, `coupon`, `brand`, `product`, `selection`, `page`, `web`), `ref` (the campaign code, promotion id, coupon id, brand slug, product SKU code, selection slug, or the category key of a category page), `page_code` (`LinkPageCode`: `home`, `cart`, `orders`, `gift_cards`, `points`, `category`) for page targets, and `url` (absolute https) for web targets, which are valid in email only. Opening a coupon target claims the coupon for the signed-in customer. `push.PushNotification` gains an optional `target`; authored customer messages use it and leave `action_url` and `image` empty, while templates keep `action_url`.

Email blocks gain links and products. `template.EmailTemplateBlock` gains `target` (a button links with exactly one of `action_url` or `target`; a target on an image makes it a link), `links` (paragraph text marks linked words as `[words]{n}`, n from 1 to 20, and each `template.EmailTextLink` pairs an `id` with its `target`; every marker has one link, no link is unused and markers do not nest) and `products`. The new block kind `products` carries `template.EmailProductsBlock`: `source` (`EmailProductsSource`: `skus`, `selection`, `brand`), `sku_codes` (1 to 12 for skus), `selection_slug`, `brand_slug`, `columns` (2 or 3), `limit` (3, 6 or 9 for selection and brand) and `show_price`. `template.EmailBlockStyle` gains `background_color` and `text_color` (`#RRGGBB`, button blocks only). A text placeholder token may carry a fallback, `{{customer.given_name|"there"}}`: a double-quoted literal of at most 40 characters printed when the value is blank, which translations may translate.

New Notification-owned package `contracts/notification/message` describes staff-authored customer messages. `CustomerMessage` has `code`, `country_code`, `title` (1 to 120 characters after trimming, staff-facing), `channel` (push or email, one per message), `topic_code`, `audience`, `content` (the existing `template.NotificationContent`), `status` (`CustomerMessageStatus`: `draft`, `scheduled`, `sending`, `sent`, `failed`), `scheduled_at` (UTC), `recipient_count`, `sent_at`, `delivery`, `revision` and the audit fields; `CustomerMessageSummary` is its list row. `CustomerMessageAudience` is saved as rules and resolved again at send: `states` (NSW, VIC, QLD, WA, SA, TAS, ACT, NT; empty means all), `gender` (`AudienceGender`: `any`, `female`, `male`, `non_binary`), `include_unset_gender` and `orders` (`CustomerMessageOrderRule`: `mode` as `AudienceOrderMode` `none` or `count`, `min_count` 0 to 1000 meaning more than that many orders, and `from` before `to`, UTC, at most two years apart). `CustomerMessageDeliverySummary` carries totals (`CustomerMessageDeliveryCounts`: `sent_to`, `delivered`, `failed`, `skipped`, each recipient counted once by its latest run) and `runs`, each a `CustomerMessageDeliveryRun` with `run_id`, `kind` (`CustomerMessageRunKind`: `send`, `resend`), `scope` (`CustomerMessageRunScope`: `all`, `failed`), `started_at`, `completed_at`, `status` (`CustomerMessageRunStatus`: `queued`, `sending`, `completed`, `failed`) and its own counts. `CustomerMessageHistoryEvent` has `id`, `type` (`CustomerMessageEventType`: `created`, `edited`, `scheduled`, `rescheduled`, `unscheduled`, `sent`, `resent`, `deleted`), `actor` (staff email), `at`, `changed_fields` (`CustomerMessageField`: `title`, `channel`, `topic`, `push_title`, `push_body`, `push_target`, `subject`, `preheader`, `email_blocks`, `audience`, `translations`), `detail` and `recipient_count`. Notification owns the routes, the send, schedule, unschedule, resend (scope `failed` or `all`) and test-send (one of `en`, `zh-TW`, `zh-CN`) request bodies, validation, audience resolution, scheduling and delivery.

The change is additive: every new field on an existing model is omitted when empty, existing templates, messages and notifications encode and decode unchanged, and no data migration is needed. Notification adopts this version; every other service may bump without code changes.

## v53.70.0 (2026-12-09)

Tier ladder on shelf-label promotion terms. New Pricing-owned `pricebook.SellingPromotionTierTerms` is one tier of a tiered-price deal as shown to a customer: `minimum_base_units` (the tier's threshold), exactly one authored offer (`unit_price` for a fixed price per unit, `total_price` for a fixed price of the threshold units together, or `discount_basis_points` for a percentage off), and `promotion_total_price` (what checkout charges for exactly the threshold units of the display line's product under this tier alone, rounded and taxed as checkout does; omitted when checkout would not apply the tier to that line on its own or the total could not be priced, such as a threshold that is not a whole number of the line's packages). `pricebook.SellingPromotionTerms` gains `tiers` (every tier, ascending threshold) and `tier_mix_allowed` (the units of every product the deal names pool toward one threshold; never set without `tiers`, and absent with `tiers` means each product counts on its own). `promotion_units` and `promotion_total_price` keep their meaning and still describe the lowest tier only. A higher tier may be a shallower discount than a lower one, so clients compare tiers by `promotion_total_price` per unit. Pricing fills the ladder and owns whether a tier applies; Supply reads it to print the tier with the lowest unit price on ESL labels.

The change is additive: every new field on an existing model is omitted when empty, existing records encode and decode unchanged, and no data migration is needed. Pricing and Supply adopt this version; every other service may bump without code changes.

## v53.69.0 (2026-12-08)

Shelf-label promotion totals, product video and stock count requests. Pricing-owned `pricebook.SellingPromotionTerms` gains `promotion_units` (how many units the shopper buys to get the deal: 1 for a single-unit price deal, the required quantity of a bundle or quantity deal, qualifier plus gift on a same-SKU BOGO, the units in one case on a case deal) and `promotion_total_price` (the total the shopper pays for those units under the deal, rounded as checkout rounds), so ESL labels can show "Any 2 for $28" without deriving it. Supply-owned `product.ProductContent` gains `video`, an optional `classification.ObjectMediaRef` (a managed media code, the same reference as the cover image). New Supply-owned `warehouse.StockCountRequestRecord` is a location count submitted for office approval instead of applied at once: `id`, `number` (`CR-…`), `depot_code`, `location_code`, optional `market_code`, `mode` (EACH, CASE or MIXED, as for location counts), `status` (`StockCountRequestStatus`: `PENDING`, `APPROVED`, `REJECTED`, `CANCELLED`), `reason_code` (the location count reason codes), `note`, `requested_by`, `requested_at`, `decided_by`, `decided_at`, `decision_reason`, `snapshot_token`, `lines`, `revision`, `created_at` and `updated_at`. Each `warehouse.StockCountRequestLine` names `sku_code`, `package_code`, optional `date_mark` and `lot_id`, `expected_base_units`, `counted_base_units`, `result` (`StockCountRequestLineOutcome`: `PENDING`, `APPLIED`, `REFUSED`), optional `refusal_reason` and the signed `applied_base_units`. New `warehouse.StockCountRecord` is the history entry of one confirmed count of a product and package at a location: `id`, `depot_code`, `location_code`, `sku_code`, `package_code`, optional `date_mark`, `counted_at`, `counted_by`, `matched`, `expected_base_units`, `counted_base_units`, `source` (`StockCountRecordSource`: `location_count`, `count_request`, `backfill`), optional `request_id` and `count_id`. Supply owns the count request routes, numbering, the `stock.count.approve` permission check and the approval rules; Pricing fills the promotion totals.

The change is additive: every new field on an existing model is omitted when empty, existing records encode and decode unchanged, and no data migration is needed. Pricing and Supply adopt this version; every other service may bump without code changes.

## v53.68.0 (2026-12-08)

Order discount adjustments added by staff edits. New Pricing-owned `quote.OrderDiscountAdjustment` records one adjustment an order edit added beside the order's create-time special discount (`manual_discount`), which an edit never replaces or removes: `id` (the edit id that added it), `mode` (`ManualDiscountMode`: `percent`, `amount`, `set_total`), exactly one requested value for the mode (`percent_basis_points` signed, `requested_amount` signed, or `target_total`, the new eligible products total), `base_total` (the eligible products total just before the adjustment), the signed `applied_amount` and `applied_tax` (positive takes off, negative adds back; they follow their lines, so a removed line takes its share with it), `reason_code`, `reason`, `actor_user_id`, `applied_at`, and `legacy` (an administrative discount recorded before adjustments existed, carried with its amount unchanged). New `quote.DiscountAdjustmentLineAllocation` (`adjustment_id`, signed `allocated_gross` and `allocated_tax`) is one line's share of one adjustment. `quote.PriceSnapshot` gains `discount_adjustments` (the line's shares, folded into its money fields like `manual_discount`), and `order.Order` gains `discount_adjustments` (every adjustment, in applied order, already included in `discount_amount`). Each edit that includes an adjustment adds one entry; earlier entries stay. Pricing owns valuation, bounds and allocation; Orders owns the edit routes, permissions, the customer-facing projection (which omits the list) and the amendment request and response DTOs.

The change is additive: every new field is omitted when empty, existing orders and price snapshots encode and decode unchanged, and no data migration is needed. Pricing and Orders adopt this version; every other service may bump without code changes.

## v53.67.0 (2026-12-08)

New campaign and ad set from an ad draft. `ads.AdDraftPlacement` gains the creation-only settings a `new` placement needs beside its two `AdChangeSet`s (`campaign`, `ad_set`): `campaign_name`, `ad_set_name`, the Meta `objective` (`AdCampaignObjective`: `outcome_sales`, `outcome_traffic`, `outcome_app_promotion`), `optimization_goal` (`AdOptimizationGoal`: `offsite_conversions`, `value`, `link_clicks`, `landing_page_views`, `app_installs`), `billing_event` (`AdBillingEvent`: `impressions`, `link_clicks`) and `promoted_app` (`AdPromotedApp`: `application_id`, `object_store_url`), and the Google `campaign_type` (`AdCampaignType`: `display`, `performance_max`). `ads.AdDraft` gains `platform_objects`, a list of `AdDraftPlatformObject` (`kind`: `budget`, `campaign`, `ad_set`, `ad`; `id`; `outcome`: `created`, `deleted`, `left_paused`) naming every object any submission of the draft created and what became of it after a mid-way failure, so an object a failed attempt left paused stays listed after a retry. The sales promoted object (the storefront dataset and `PURCHASE`) is not on the draft: Insights supplies it from configuration. Insights owns the draft routes, which settings each platform requires, the objective/goal pairings, the platform translation, validation, rollback and the `paid_ad.publish` rule for creating a campaign or ad set. [Backend-Insights #129](https://github.com/Potato-Mart/Backend-Insights/issues/129)

The change is additive: every new field is omitted when empty, an existing placement and a draft written before this version encode and decode unchanged, and no data migration is needed. Insights adopts this version; every other service may bump without code changes.

## v53.66.0 (2026-12-08)

Coupon redemption restricted by delivery destination. New `geography.DeliveryDestinationScope` (`administrative_area_codes`: ISO 3166-2 codes such as `AU-NSW`; `shipping_zone_ids`: Orders `/v1/shipping/zones` ids) restricts an offer to orders delivered to the listed places, as opposed to `geographic_scope`, which matches the fulfilment depot path. Both lists empty or omitted means no restriction; when both are set, matching either list is enough. `promotion.PromotionControls` gains `delivery_destination` (`*geography.DeliveryDestinationScope`), so `coupon.Coupon.controls` carries it. Coupons enforce it at redemption only, never in `receiving_eligibility`. Pricing rejects it on promotions until promotions can enforce it, because promotion prices are shown before a delivery address exists. [Backend-Shared-Contract #194](https://github.com/Potato-Mart/Backend-Shared-Contract/issues/194)

New `geography.DeliveryDestination` (`administrative_area_code`: ISO 3166-2 code of the delivery address; `shipping_zone_id`: the Orders shipping zone the order resolved to) is the order fact Orders sends to Pricing with the quote, the checkout-benefit preview and reserve, and the order amendment calls, as an optional `delivery_destination` field on those service-owned requests. Orders verifies both values from the delivery address and shipping quote; they are never client-supplied. The fact is absent for pickup and POS orders. The request DTOs, matching, validation and the coupon-rejected outcome stay with Pricing ([Backend-Pricing #497](https://github.com/Potato-Mart/Backend-Pricing/issues/497)) and Orders ([Backend-Orders #640](https://github.com/Potato-Mart/Backend-Orders/issues/640)).

The change is additive: every new field is omitted when empty, existing coupons and promotions decode unrestricted, and no data migration is needed. Services that strictly decode Pricing coupon or promotion responses (Backend-Customers campaign offers) must adopt this version before any restricted coupon is saved; every other service may bump without code changes.

## v53.65.0 (2026-12-08)

Purchase order archive for the Soon arrivals Current and Archived tabs. `procurement.PurchaseOrder` gains `archived_at` and `archived_by`, which hide an open order from the current Soon arrivals list. Archiving is a visibility flag, not a lifecycle state: it never changes `status`, and no `ARCHIVED` status is added. Confirming a receipt against an archived order clears both fields, so the order returns to the current list. Supply owns the archive and unarchive routes, their request bodies, the archivable statuses (`SUBMITTED`, `CONFIRMED`, `PARTIALLY_RECEIVED`), the `archived` list filter, authorization and the history entries it writes. [Backend-Supply #746](https://github.com/Potato-Mart/Backend-Supply/issues/746)

The change is additive: both fields are omitted when empty, existing documents decode as not archived, and no data migration is needed. Supply adopts this version; every other service may bump without code changes.

## v53.64.0 (2026-12-07)

Customer notice when staff change a delivery date or time window. Orders publishes a new `order.delivery_changed` v1 event on `order-events` (`OrderDeliveryChangedEvent`: `order_id`, `order_number`, `retail_customer_number`, `organisation_access_id`, `market_code`, `country_code`, `depot_code`, `delivery_method`, `previous` and `revised` as `OrderDeliveryWindow` (`delivery_date`, `start_at`, `end_at`, `timezone`), `changed_at`, `override_key`) when a staff delivery override changes the order's delivery date or time window, in the override's transaction and also after shipment. It is not published when only the delivery method, company or fee changes, when the same override is replayed, or for a cancelled order. `start_at` and `end_at` are UTC instants and are omitted when the order has no time window; `delivery_date` is the local date in `timezone` (IANA), which is for display. Consumers notify the customer and use `override_key` as the notification dedupe key; there is no opt-out flag. The Orders override route, its request and response DTOs, validation and the Notification templates stay with the owning services.

The change is additive: no existing type, field, JSON name or event version changes, and no data migration is needed. Services that validate with `IsValid`, and every other `order-events` subscriber, must take this version and acknowledge and skip `order.delivery_changed` before Orders publishes it; Insights takes it first, and Notification consumes the event later. Identity stays on `/v47` and is unaffected. Every other service may bump without code changes.

## v53.63.0 (2026-12-07)

- Added the Insights-owned `contracts/insights/rankings` package with the storefront sales ranking shapes Insights serves on its public ranking routes. `RankingList` is one page of top picks or a category's ranking (`generation`, `catalogue_generation`, `pricing_generation`, `ranking_generation`, `as_of`, `stale`, `channel_split_available`, `timezone`, `market_code`, `total`, `page`, `page_size`, `items`); each `RankingRow` carries `sku_code`, `market_code`, the 1-based `rank` and the optional `sales_performance` (the existing `product.SalesPerformanceStats`, so clients read `last_7_days.net_units` from the same shape as product detail). `ranking_generation` names the immutable ordering a client pages through; `total` counts every ranked row.
- Added the "ranks" projection: `RanksList` (`as_of`, `timezone`, `market_code`, `ranking_generation`, `total`, `page`, `page_size`, `items`) of `RanksRow` (`sku_code` and `category_ranks` as the existing `product.CategorySalesRank`; never null, empty when the product has no rank).
- Added the per-category rank list: `CategoryRankList` (`market_code`, `as_of`, `generation`, `items`) of `CategoryRankEntry` (`sku_code`, `category_code`, `rank`). A product in several categories has one entry per category.

Additive: no existing type, field, JSON name or event version changes and no data migration is required. Insights takes this release to type its ranking responses; every other service may bump without code changes.

## v53.62.0 (2026-12-06)

- Added optional processor charge facts to `payment.Payment`, all omitted when empty: `card` (`PaymentCardDetails`: `brand`, `last4`, `funding`, `country`, `wallet` = `apple_pay` | `google_pay` | empty), `fee_details` (`[]PaymentFeeDetail`: `type`, `amount` as `money.Money`, `description`), `available_on` (time), `risk` (`PaymentRiskAssessment`: `level`, `score` as `*int`, `seller_message`, `network_status`), `checks` (`PaymentCardChecks`: `cvc_check`, `address_line1_check`, `address_postal_code_check`, `three_d_secure_result`) and `receipt_url`. String values are stored exactly as the processor (Stripe) returns them; they are not enums. `fee_details` is the breakdown behind the existing `processor_fee`. `card` never holds the full card number, expiry or CVC.

Additive: no data migration is required; consumers that ignore the new fields are unaffected. Backend-Payments must take this release to record and return the facts.

## v53.61.0 (2026-12-04)

- Added `warehouse_enums.StockLocationReservePriority` (`CASE`, `EACH`, `NO_PRIORITY`) and the optional `StockLocation.reserve_priority`. Supply ranks a depot's locations by it before expiry when it reserves stock: an EACH line takes stock from EACH locations first and a CASE line from CASE locations first. An empty value reads as `NO_PRIORITY`. It does not change `handling_mode`.
- Added the Supply-owned `warehouse.DepotReserveOrder` record: a shop depot's staff-set order of depots (the shop and its supporting depots) for CASE lines and for EACH lines. Empty lists keep Supply's default order.

Additive: no data migration is required; consumers that ignore the new field and record are unaffected. Backend-Supply must take this release to store and use the new settings.

## v53.60.0 (2026-12-03)

- Add the optional `enabled` (`*bool`) to campaign `Placement`. Absent (`nil`) means enabled, so every existing placement stays shown. An explicit `false` keeps the placement's media and priority but hides it from the storefront, letting staff switch one placement off without deleting its artwork. It is a pointer so an absent value never decodes as `false`, and it is omitted on the wire when `nil`.

The change is additive: the new field is optional and omitted when empty, no existing type, field, JSON name or event version changes, and no data migration is needed. `CampaignComparableEvent` carries the same `Placement` record, so forecasting inputs gain the field too. Customers takes this release to store the flag and leave disabled placements out of storefront campaign reads; every other service may bump without code changes.

## v53.59.0 (2026-11-30)

- Add the optional `subdivision_code` (`string`) to `OrderCreatedEvent` and `OrderFact`: the delivery address state or territory code, for example `VIC`. It is empty for pickup orders or when no delivery address is known. Insights uses it to break sales down by state.
- Add the optional `birth_month` (`int`, `1`–`12`) to `CustomerRegisteredEvent`, `CustomerProfileUpdatedEvent` and `CustomerStatusChangedEvent`. It is the customer's birth month only; the full date of birth never leaves Customers, and zero (omitted) means unknown.

The change is additive: every new field is optional and omitted when empty, no existing type, field, JSON name or event version changes, and no data migration is needed. Orders and Customers take this release to publish the fields and Insights to read them; Identity stays on `/v47` and is unaffected. Every other service may bump without code changes.

## v53.58.0 (2026-11-30)

Insights analytics and personalisation. Insights becomes the single source of admin analytics and the engine for "also bought", trending, "you might love" and search terms. This release carries only the shared event vocabulary those projections are built from; routes, request and response DTOs, validation, consent enforcement and the projection workflows stay with the owning services.

- **New topic.** `routing.EventTopicSearchEvents` (`search-events`): Supply publishes first-party storefront search facts; Insights consumes them.
- **Order revision and campaign (Orders).** `OrderCreatedEvent`, `OrderStatusChangedEvent` and `OrderCancelledEvent` gain optional `revision` (`int64`), and `OrderCreatedEvent` and `OrderFact` gain optional `campaign_id`; `OrderFact` also gains optional `revision`. A consumer applies an order event or fact only when its revision is newer than the one it holds; zero means the publisher predates revisions.
- **Product status enrichment (Supply).** `CatalogProductStatusChangedEvent` gains optional `storage_type` and `market_code`.
- **Customer status and market (Customers).** `CustomerRegisteredEvent` and `CustomerProfileUpdatedEvent` gain optional `status` (`ACTIVE`, `INACTIVE`, `BLOCKED`, `CLOSED`), `market_code` and `country_code` (from the default shipping address) and `revision`. New `customer.status_changed` v1 (`CustomerStatusChangedEvent`: `customer_number`, `previous_status`, `status`, `market_code`, `country_code`, `revision`, `changed_at`, `changed_by`, `request_id`), `wholesale.application_changed` v1 (`WholesaleApplicationChangedEvent`: `application_id`, `organisation_code`, `previous_status`, `status` of `SUBMITTED`, `APPROVED` or `REJECTED`, `market_code`, `country_code`, `revision`, `changed_at`, `changed_by`) and `wholesale.organisation_changed` v1 (`WholesaleOrganisationChangedEvent`: `organisation_code`, `previous_status`, `status`, `category`, `tax_registered`, `market_code`, `country_code`, `revision`, `created_at`, `approved_at`, `changed_at`), all on `customer-events` and carrying no contact details.
- **Personalisation consent (Notification).** New `preference.PersonalisationConsent` (`granted`, `policy_version`, `source`, `changed_at`) and the optional `NotificationPreferences.personalisation`; absent means no answer was recorded, which services treat as not granted. New `notification.personalisation_consent_changed` v1 on `customer-events` (`PersonalisationConsentChangedEvent`: `customer_number`, `granted`, `policy_version`, `source`, `revision`, `changed_at`); `granted: false` is a withdrawal.
- **Coupon facts (Pricing).** New `analytics.coupon_fact` v1 on `storefront-events` (`CouponFact`: `fact_id`, `coupon_id`, `coupon_code`, `assignment_id`, `action` of `ISSUED`, `ASSIGNED`, `REDEEMED` or `VOIDED`, `retail_customer_number`, `order_number`, `market_code`, `country_code`, `acquisition_source`, `fact_occurred_at`).
- **Payment facts (Payments).** `PaymentFact` gains optional `depot_code`, `retail_customer_number`, `pos_session_id` and `register_code`; `RefundFact` gains optional `request_id` and `method`. New `analytics.stripe_fee_fact` v1 on `payment-events` (`StripeFeeFact`: `fact_id`, `payment_id`, `order_number`, `gross`, `fee`, `net`, `market_code`, `country_code`, `settled_at`, `fact_occurred_at`; `net` is `gross` less `fee`), `analytics.refund_request_fact` v1 on `refund-events` (`RefundRequestFact`: `fact_id`, `request_id`, `order_number`, `outcome` of `REQUESTED`, `APPROVED`, `REJECTED` or `CANCELLED`, `amount`, `source`, `market_code`, `country_code`, `fact_occurred_at`) and `analytics.pos_session_fact` v1 on `payment-events` (`POSSessionFact`: `fact_id`, `session_id`, `register_code`, `depot_code`, `action` of `OPENED` or `CLOSED`, `opening_float`, `totals_by_method` as `POSMethodTotal` (`method`, `sales`, `refunds`, `count`), `cash_movements`, `market_code`, `country_code`, `fact_occurred_at`). Money stays integer minor units.
- **Procurement events (Supply).** New on `stock-events`: `procurement.purchase_order_changed` v1 (`PurchaseOrderChangedEvent`: `purchase_order_number`, `supplier_code`, `depot_code`, `status`, `expected_at`, `lines` as `PurchaseOrderLine` (`sku_code`, `ordered_units`, `received_units`, `units_per_carton`), `revision`, `changed_at`), `procurement.supplier_changed` v1 (`SupplierChangedEvent`: `supplier_code`, `name`, `status`, `freight_mode`, `lead_time_days`, `revision`, `changed_at`) and `procurement.replenishment_setting_changed` v1 (`ReplenishmentSettingChangedEvent`: `sku_code`, `depot_code`, `units_per_carton`, `minimum_order_quantity`, `target_days`, `second_delivery_days`, `revision`, `changed_at`). The carton size travels as `units_per_carton` (Go field `CartonSize`) because `carton_size` is a retired JSON key.
- **Search facts (Supply).** New `analytics.search_fact` v1 on `search-events` (`SearchFact`: `fact_id`, `query` of at most 64 characters, `normalised_query`, `result_count`, `clicked_sku_code`, `position`, `locale`, `market_code`, `channel` of `web`, `ios` or `android`, `anonymous_id_hash`, `retail_customer_number`, `fact_occurred_at`). The anonymous id is only ever sent hashed, and a consumer uses `retail_customer_number` for personalisation only while the customer's personalisation consent is granted.

The change is additive: every field added to an existing type is optional and omitted when empty, no existing type, field, JSON name or event version changes, and no data migration is needed. Services that validate with `IsValid` reject the new event types and `search-events` until they take this version, so Insights must take it before Orders, Customers, Notification, Pricing, Payments and Supply publish the new events or fields. Identity stays on `/v47` and is unaffected. Every other service may bump without code changes.

## v53.57.0 (2026-11-30)

- Add the shared `commerce_enums.PricePolicy` leaf enum (`keep`, `override`) for package option switching. When staff move recorded stock, an order line, a refund line or a package price entry to a different package option, each owner records whether the recorded price was kept or replaced by an amount staff typed; the typed amount stays on the owning record in minor units. Supply sends it to Orders on the package re-pin, and Orders, Payments and Pricing record it on their own lines and entries. The contract stays model-only: the Supply `POST /v1/stock/package-switches` and `GET /v1/stock/package-switches/preview` routes, the Supply `PATCH /v1/damage-reports/:id` edit, the Orders internal `POST /v1/internal/orders/:order_number/items/:item_id/package-repin` route and `package_replacements` amendment input, the Payments refund line fields and the Pricing `POST /v1/package-price-entries/move-package` route, with their request and response DTOs, validation and service scopes, stay with the owning services. Package options keep using `packaging.PackageOptionRef`.
- Add the optional `warehouse.DamageReport.revision` (`int64`, omitted when zero). Supply increments it on every staff edit of a damage report and appends the edit, with its reason, to the existing `history`; reports saved before edits existed read `0`. The edit request and its `expected_revision` check stay with Supply.

The change is additive: one new enum type and one optional field, no existing type, field, JSON name or event version changes, and no data migration is needed. Supply, Orders, Payments and Pricing take this release to share the enum; Identity stays on `/v47` and is unaffected. Every other service may bump without code changes.

## v53.56.0 (2026-11-30)

- Add `order.PlacedByStaff` (`user_id`, optional `email`) and the optional `Order.placed_by_staff`. Orders sets it at checkout when a staff member placed the order on the buyer's behalf through a delegated wholesale session, and leaves it absent for an order the buyer placed. It is staff evidence: staff and internal order reads carry the record, while customer read models reduce it to a boolean (`placed_by_staff: true`) and never expose who the staff member was. The contract stays model-only, so the delegated session, its token and the decision to stamp an order stay with Identity and Orders.

The change is additive: the field is optional and omitted when empty, no existing type, field, JSON name or event version changes, and no data migration is needed. Orders must take this release to produce the field, and Notification must take it to read the field when it adds the staff-placed sentence to the wholesale order confirmation. Identity stays on `/v47` and is unaffected. Every other service may bump without code changes.

## v53.55.0 (2026-11-28)

Paid advertising on Meta and Google ([Backend-Insights #103](https://github.com/Potato-Mart/Backend-Insights/issues/103), [#104](https://github.com/Potato-Mart/Backend-Insights/issues/104), [#105](https://github.com/Potato-Mart/Backend-Insights/issues/105), [#106](https://github.com/Potato-Mart/Backend-Insights/issues/106), [Backend-Orders #576](https://github.com/Potato-Mart/Backend-Orders/issues/576), [Backend-Customers #231](https://github.com/Potato-Mart/Backend-Customers/issues/231), [Backend-Identity #241](https://github.com/Potato-Mart/Backend-Identity/issues/241), [Potato-Mart-DevOps #884](https://github.com/Potato-Mart/Potato-Mart-DevOps/issues/884)). Staff will be able to see what each Meta and Google ad spent and which genuinely paid orders it produced, adjust delivery without leaving our admin, and build ads from the media library or an existing page post. This release carries only the shared vocabulary that makes those reads and writes comparable across services: the click evidence an order is stamped with, the ads module's own records and enums, the reversal evidence a cancellation or refund needs, and one new refund event. Routes, request and response DTOs, validation, authorization, the platform calls and the attribution workflow stay with the owning services, as do the `paid_ad.*` permission keys, which Identity seeds in its own catalogue. The change is additive: every new field is optional and omitted when empty, no existing type, field, JSON name or event version changes, and no data migration is needed.

- **Paid ads (Insights).** New `contracts/insights/ads` package with the shared ads records: `AdPerformanceRow`, `AdPerformanceBucket` and `AdPerformanceTotals` for the performance read; `AdSyncState`, `AdConnection` and `AdAccount` for how current and how healthy each platform is, carrying masked account numbers and never a token, key or any part of one; `AdBudget`, `AdBidding`, `AdTargetingSummary`, `AdSchedule`, `AdChangeSet` and `AdChangeRecord` for delivery changes, where `AdChangeSet` is the one normalised shape used for both the before and the after of a change; `AdTrackingSettings` with `AdAttributionPolicy` and `AdGuardrails`; `AdHealthCheck`; `AdPagePost`; `AdDraft` with `AdDraftPlacement`, `AdCreative`, `AdCopy` and `AdLanding`; `AdEntityRef`; `AdAttributedOrder` and `AdAttributedOrderSummary`; and `AdDeliveryEstimate`. Money is a list by currency wherever a figure can span ad accounts, so amounts in different currencies are never summed, and ratios are integer basis points rather than floats. Platform-reported conversions stay separate from our own attributed orders and revenue: the two are measured differently and neither corrects the other. The leaf `ads_enums` package adds 22 closed enums, among them `AdPlatform` (`meta`, `google`), `AdLevel` (`campaign`, `ad_set`, `ad`), `AdEntityStatus`, `AdReviewStatus`, `AdBidStrategy`, `AdChangeStatus` (`pending`, `applied`, `failed`, `conflict`), `AdChangeSource` (`admin`, `platform`), `AdDraftStatus` (`in_review`, `approved`, `rejected`, `active`), `AdHealthSeverity`, `AdHealthCheckCode`, `AdPostType`, `AdPostIneligibilityReason`, `AdCallToAction`, `AdLandingKind`, `AdAttributionModel` (`last_click`, `first_click`), `AdConsentState` (`granted`, `denied`), `AdSourcePlatform` (`web`, `ios`, `android`), `AdAppTrackingStatus`, `AdCreativeSource`, `AdPlacementMode`, `AdConnectionStatus` and `AdCredentialStatus`.
- **Ad click on the order (Orders).** New `order.AdClick` (`last`, `first`, `consent`) is what a client hands to checkout: `order.AdClickSnapshot` carries the tracking parameters, the platform click id and the Meta browser values, the landing path with its query string stripped, when the click was captured, which client captured it and the iOS tracking answer. `order.AdConsent` records `ad_storage`, `ad_user_data` and `ad_personalization`, all denied by default, where an absent answer is a denial and never assumed consent. `order.AdAttribution` is the server-derived read-only result — platform, campaign, ad-set and ad ids, the resolved click and when it happened — and `Order` gains optional `ad_attribution` so an order detail page can show it. None of these records carries a name, email address, phone number or postal address, and the platform is decided by Orders from the tracking parameters rather than trusted from the client.
- **Paid-order event (Orders).** `OrderPaidEvent` gains optional `ad_attribution`, `revenue`, `is_first_paid_order`, `source_platform` and `hashed_email` / `hashed_phone` / `hashed_external_id`. `revenue` is the merchandise value net of tax and net of discount, excluding shipping: deliberately neither `amount_paid`, which is settlement evidence, nor `subtotal`, which is before discount, so one figure serves both our reporting and the purchase value sent back to a platform. The hashed fields are normalised SHA-256 digests and nothing else; a raw contact detail must never appear in this event, the digests are present only when `ad_user_data` consent was granted, and they exist for server-side conversions and must never be copied into a read API, a report or a durable projection. Absence of any of these fields is missing evidence, never a zero.
- **Reversal evidence (Orders, Payments).** New `ads.AdConversionWithdrawal` (`full`, `withdrawn_revenue`, `remaining_revenue`) is what an advertising consumer needs to withdraw or restate a conversion it already reported. `OrderCancelledEvent` and `RefundCompletedEvent` each gain an optional `ad_conversion_withdrawal`. It is deliberately not the refund `amount`, which includes tax and shipping: a conversion is withdrawn on the same basis the purchase was reported, so a full reversal retracts it and a partial one lowers its value without a consumer recomputing anything.
- **Refund alternative answered (Payments).** `routing.EventTypeRefundAlternativeAnswered` (`refund.alternative_answered`, v1 on refund-events) and its payload `payments.RefundAlternativeAnsweredEvent` (`refund_request_id`, `order_number`, `revision`, `decision`, `answered_by`, `answered_at`, `market_code`, `country_code`) announce that staff recorded the customer's answer to an alternative refund offer, so queued offer notifications can be retired when the offer is answered rather than only when a newer offer supersedes it ([Backend-Notification #133](https://github.com/Potato-Mart/Backend-Notification/issues/133)). `revision` is the proposal revision being answered, so an answer for a superseded offer is recognisable as obsolete. The new `payment_enums.RefundAlternativeDecision` names the outcome (`accepted`, `rejected`, `withdrawn`); a rejected or withdrawn offer leaves the refund request open, which `refund.request_closed` still announces separately. Like the offer event, it is published before any refund is executed and never announces money movement.

Insights must take this release first, because every ads read and write is built on these models, followed by Orders for the ad click, the order field and the paid and cancelled events, Customers for the ad-creative media the ads module reads, Payments for the refund withdrawal evidence and the new refund event, and Notification for the handler that retires queued offer channels. Services that validate with `IsValid` reject `refund.alternative_answered` until they take this version, so Notification must take it before Payments publishes. Identity stays on `/v47` and is unaffected by this release; its new `paid_ad.*` permission keys are catalogue data it seeds itself, not contract constants. Every other service may bump without code changes.

## v53.54.0 (2026-11-27)

- Add `payments.GiftCardRefundPart` (`benefit_reservation_id`, `gift_card_refund_amount` as `{amount_minor, currency}`) and the optional `RefundCompletedEvent.gift_card_refund_parts`, one part per gift card benefit reservation a refund restored. Each part has a non-empty reservation id and a positive amount, all parts in one event share a currency, and no reservation appears twice. The contract stays model-only, so Payments enforces these rules when it publishes and consumers reject an event that breaks them.
- When `gift_card_refund_parts` is present it is authoritative. The existing `benefit_reservation_id` and `gift_card_refund_amount` mirror its first part, so a reader that only knows the single fields restores at most the first reservation and never more than was refunded to it. Events without parts keep their current meaning.
- `payment_allocations` now sums to `amount` less the sum of `gift_card_refund_parts` when parts are present, otherwise less `gift_card_refund_amount` as before. The `refund.completed` event version is unchanged.
- Add `membership_enums.TierDisplayColour` with the tokens `bronze`, `silver`, `gold`, `platinum`, `black` and `diamond`, and the optional `TierProgressTier.display_colour`. It is a colour token for the tier chip, never a hex value; each client maps the token to its own palette.
- Additive. Every new field is omitted when empty, so stored records and readers that ignore them are unaffected. Consumer action: Payments publishes `gift_card_refund_parts` and mirrors the first part in the single fields; Pricing reads the parts first and falls back to the single fields for older events, and fills `display_colour` on tier progress; other services may bump without code changes.

## v53.53.0 (2026-11-26)

- Add `shipping_enums.DeliveryTimeBand` with `standard`, `late_night` and `early_morning`. A delivery window is `late_night` when it overlaps local 21:00–24:00, otherwise `early_morning` when it overlaps local 00:00–07:00, otherwise `standard`. Overlap is strict, so a window ending exactly at 21:00 or starting exactly at 07:00 is `standard`. The band is evaluated in the slot's own IANA timezone.
- Add the optional `DeliverySlot.time_band` and `DeliverySlot.requires_time_acknowledgement`. Orders sets them on each offered slot; the flag means the customer is asked to confirm a late-night or early-morning window.
- Add the optional `DeliverySelection.time_band` and `DeliverySelection.time_acknowledged_at`, the UTC instant the customer confirmed the window. `OutboundShipment.delivery_selection` carries both unchanged into fulfilment.
- Meaning change for `CustomerTierProgress`: `next_tier`, `remaining_qualifying_spend`, `progress_basis_points` and `is_max_tier` are relative to the customer's effective tier, the earned or the assigned tier, whichever ranks higher. `progress_basis_points` measures qualifying spend from $0 toward the next tier's threshold. The wire shape is unchanged.
- Additive. Every new field is omitted when empty, so stored records and readers that ignore them are unaffected. Consumer action: Orders populates `time_band` and `requires_time_acknowledgement` and records the acknowledgement on the selection; Pricing computes tier progress against the effective tier; other services may bump without code changes.

## v53.52.0 (2026-11-25)

- Add `pricebook.SellingQuickSaleDisplay` and the optional `SellingPriceDisplay.quick_sales`. Pricing fills it only on retail POS displays at a store: every POS Quick sale offer that applies now to one package of the line's package option, list and scan-only offers alike, cheapest first. Each entry carries `offer_code`, `revision`, `lot_id`, `whole_lot`, `requires_lot_scan`, `price`, `regular_price` (the WAS price), `effective_percent_off`, `past_best_before`, `phase_ends_at`, `sell_until` and `timezone`.
- Label precedence: the first entry whose lot still has stock is the shelf-label price. It outranks `effective_unit_price` and every promotion, campaign and standing special; only a custom price bound to the label outranks it. `phase_ends_at` is the exclusive end of the current POS phase, and the line's `valid_until` is no later than the earliest one. `sell_until` is the date the label prints: the lot's date mark before it, or the past-best-before cutoff after it.
- Add the optional `SellingPromotionDisplay.names`, the promotion's approved localized names. `valid_until` already carries its end.
- Additive. Both fields are omitted when empty, so stored records and readers that ignore them are unaffected. Consumer action: Pricing fills them; Supply ESL reads them; other services may bump without code changes.

## v53.51.0 (2026-11-25)

- Add `StockLocation.role` (`warehouse_enums.StockLocationRole`). The only value is `DISPLAY`, a customer-facing display location such as a frozen display `A7FD-xx`; empty means a normal location. A display location cannot be a product's location assignment or an ESL slot location. Stock behaviour is unaffected: display stock still counts, reserves and sells as before.
- Add `purchase_enums.ReceiptCorrectionReason` (`DAMAGED`, `SHORT`, `MISCOUNT`, `OTHER`) and the optional `correction_reason` on `StockMovement` and `PurchaseReceiptItem`. It is set on movements and lines recorded by a receipt quantity correction; earlier corrections read as unspecified.
- Add `classification_enums.FreightMode` (`SEA`, `AIR`, `LOCAL`, `MIXED`) and the optional `Supplier.freight_mode`. Empty means not set.
- Additive. All new fields are omitted when empty, so stored records and readers that ignore them are unaffected. Consumer action: Supply adopts the fields; other services may bump without code changes.

## v53.50.0 (2026-11-24)

- Add `Product.barcode_exempt`. It records that a product deliberately has no barcode. It is always present on the wire and is `false` on records written before this release.
- Supply refuses the flag while any barcode assignment has a value (`BARCODE_EXEMPT_CONFLICT`, 409) and clears it when the first real barcode is added. Exempt products skip the EACH barcode minimum and are labelled and scanned by SKU code.
- Additive. Readers that ignore the field are unaffected.

## v53.49.0 (2026-11-21)

- Add optional depot pickup details. `Depot.pickup_hours` is a weekly list of `DepotPickupHours` (`day_of_week`, `opens`, `closes`, `closed`). Times are "HH:MM" in the depot timezone. A closed day has no times.
- Add optional `Depot.collection_instructions` with customer-facing pickup guidance.
- Add the common `DayOfWeek` enum (`MONDAY` to `SUNDAY`). Supply validates the schedule. Existing depots and readers are unaffected.

## v53.48.0 (2026-11-21)

- Add optional quick-sale handoff evidence. Delivery slots and pickup must end before this RFC3339 deadline. Legacy records fall back to the selling-phase cutoff.

## v53.47.0 (2026-11-20)

`SellingProduct.regular_expiry_date` adds an optional date mark for the earliest sellable lot for a regular storefront order, excluding lots with active Quick sale offers. It uses the same `InventoryDateMark` shape as `expiry_date`. Supply decides which lots qualify. Existing readers can continue to use `expiry_date`.

## v53.46.0 (2026-11-20)

Paid order facts can carry optional per-item promotion allocations. Each allocation records its promotion ID, applied package count and discount in the item's currency. Older facts retain their original wire shape. Deploy strict readers before emitting allocations.

## v53.45.0 (2026-11-20)

Price entries can be scheduled ahead, and product images can carry alt text and a caption. The change is additive: one enum value and two optional fields on the shared media reference types; existing fields, JSON names and events keep their meaning, and no data migration is needed.

- **Scheduled price status (Pricing).** `PriceEntryStatus` gains `scheduled`: approved with a future `valid_from`; it becomes current at `valid_from`, when it supersedes the previously approved entry. It applies to both `PriceEntry` and `PackagePriceEntry`.
- **Product image alt text and caption (Supply).** `classification.ObjectMediaRef` (stored on `product.Images` cover, gallery and detail images) and `security.ObjectMedia` (the resolved `SellingProductImages` projection) gain optional `alt_text` and `caption` strings. `alt_text` describes the image for screen readers and failed loads; `caption` is visible text shown with the image. Both are omitted when empty, so existing JSON is unchanged. Other owners of these media types (brands, collections, selections, membership tiers, avatars, logos) leave them empty.

Readers that switch on price-entry status (Supply, Admin-Web) must accept `scheduled` before Pricing writes it. Consumers that decode media strictly must accept the new fields before Supply sends them.

## v53.44.0 (2026-11-20)

Product barcodes can be switched on and off directly. The change is additive: one optional field on two records; existing fields, JSON names and events keep their meaning, and no data migration is needed.

- **Barcode active flag (Supply).** `ProductBarcodeAssignment` and `SellingProductBarcode` gain optional `is_active`. When it is set, it decides whether the barcode is in use. When it is absent, readers keep using the `effective_from` / `effective_to` window, so stored barcodes need no backfill.
- **Deprecated for new writes.** `is_primary` and the effective window stay on the wire for existing readers. Supply stops asking staff for them and writes `is_active` instead.

Readers that decide whether a barcode is current (POS scanning, storefront, picking and packing lookups) must honour `is_active` when present before Supply writes it.

## v53.43.0 (2026-11-19)

Inventory lots can carry a warehouse-facing lot code, supplier details, purchase order and receipt references, and received base units. These fields are optional for existing lots.

## v53.42.0 (2026-11-19)

Adds the existing `PACKING_CASE_BREAK` substitution reason to the shared enum.

## v53.41.0 (2026-11-17)

Cases assembled from loose units. When no sealed case is on hand, the packing station can make up one case from loose units, possibly from several lots and buckets, and record where every unit came from. The assembly rules and the packing workflow are owned by Supply. The change is additive: one optional field, one record and one leaf enum; existing fields, JSON names and events keep their meaning, and no data migration is needed.

- **Substitution parts (Supply).** `PackageSubstitutionSnapshot` gains optional `parts`, a list of `PackageSubstitutionPart` (`allocation_id`, `bucket_id`, `lot_id`, `base_units`, optional `stock_unit_ids`): the units taken under one stock allocation from one bucket and lot.
- **Substitution reason (Supply).** `warehouse_enums.PackageSubstitutionReason` names the substitution reason codes: `CASE_SHORTAGE_EXACT_EACH` (the exact loose units from one lot and bucket, named by `lot_id` and `source_bucket_id`) and the new `CASE_ASSEMBLED_FROM_LOOSE`. `reason_code` stays a string on the wire and in Go.
- **Assembled case.** A `CASE_ASSEMBLED_FROM_LOOSE` snapshot is one case: `requested_case_count` is 1, `replacement_base_units` is the units per case, `lot_id` and `source_bucket_id` are empty, and the parts' `base_units` add up exactly to `replacement_base_units`. Each part needs an allocation id, a bucket id and a lot id with positive units, and no two parts share an allocation id. `parts` is set only for this reason. An assembled case needs no buyer consent. Supply validates these rules; the contract only carries the evidence.

Readers that take the single source from `lot_id` and `source_bucket_id`, or that accept only `CASE_SHORTAGE_EXACT_EACH` (such as the Orders checkout stock receipt), must read `parts` for `CASE_ASSEMBLED_FROM_LOOSE` and accept the new reason before Supply writes it.

## v53.40.0 (2026-11-17)

Add PaymentMethodPayID (payid) for staff-recorded PayID payments. Staff can create an order the customer pays by PayID, bank transfer or a manual method, and the order can go to picking while still unpaid. The order and payment DTOs and that workflow are owned by Orders and Payments; the only shared change is one enum value. The change is additive: no type, field, JSON name or event changes, existing values keep their meaning, and no data migration is needed.

- **Payment method (Payments).** `payment_enums.PaymentMethod` gains `payid` (`PaymentMethodPayID`): an Australian PayID (Osko) transfer the customer makes to the business PayID. Like `bank_transfer` and `manual` it is offline: no provider processes it, and staff record it once the funds arrive. It is distinct from `payto`, the Stripe-hosted PayTo flow. `IsValid` accepts the new value.

Ordinary JSON decoding already preserves the string on any version, but a service that validates with `IsValid` rejects `payid` until it takes this version, so Orders and Payments must take this release before they accept or write it. Services and clients that read `PaymentMethod` as a closed set (`Order.payment_method`, `Payment.method`, `OrderPaidEvent.method`, tender lists, register `MethodTotal` rows, Insights reporting, the POS) must tolerate `payid` before any service writes it.

## v53.39.0 (2026-11-16)

Campaigns on the POS customer display ([Backend-Customers #156](https://github.com/Potato-Mart/Backend-Customers/issues/156)). A campaign can be placed on the customer-facing screen of a POS till and targeted at the till as its own platform, separate from the web and mobile storefronts. The POS read that serves those campaigns, its authoring validation and its DTOs are owned by Customers; the only shared change is two enum values. The change is additive: no type, field, JSON name or event changes, existing values keep their meaning, and no data migration is needed.

- **Campaign vocabulary (Customers).** `campaign_enums.CampaignPlacement` gains `pos_customer_display` (`CampaignPlacementPOSCustomerDisplay`), the customer-facing screen of a POS till, next to `announcement_bar`, `home_banner`, `account_banner` and `home_modal`. `campaign_enums.CampaignPlatform` gains `pos` (`CampaignPlatformPOS`), next to `web` and `mobile`. `IsValid` accepts both new values. `audience_enums.Platform`, the offer-audience platform, is a separate enum and is unchanged: it stays `web` or `mobile`.

Ordinary JSON decoding already preserves both strings on any version, but a service that validates with `IsValid` rejects `pos_customer_display` and `pos` until it takes this version, so Customers must take this release before it accepts or serves the new placement. Clients and services that read campaign placements (`Campaign.placements`, and `forecasting.CampaignComparableEvent.placements` in Supply) must tolerate the new strings and ignore a placement or platform they do not render.

## v53.38.0 (2026-11-15)

Wallet gift cards tendered by id at the till. A till pays with a gift card bound to the cart's customer by tapping it in that customer's wallet and entering its PIN; it never receives the card's full code, which is a bearer credential. Pricing's POS wallet read gives each gift card an opaque `gift_card_id`, the till sends `{gift_card_id, pin}` instead of `{code, pin}`, and Orders resolves the id to the card through Pricing, scoped to the cart's bound customer. Those request and response DTOs are owned by Pricing and Orders; the only shared model that changes is the order's redemption snapshot. The change is additive: the new field is optional and omitted when empty, and no data migration is needed.

- **Redemption snapshot (Orders).** `order.GiftCardRedemptionSnapshot` (`Order.gift_card_redemptions[]`) gains optional `gift_card_id`, Pricing's opaque wallet gift-card id (1-64 characters, never the code), set only for a card tendered by id. Any copy of such a redemption returned to a till carries the masked code (`GC********1234`, the wallet's `masked_code` format) in `gift_card_code`, never the full code. Redemptions tendered by code omit `gift_card_id` and are unchanged.

Consumers that decode `Order` must take this version to see `gift_card_id`; older versions drop it silently, so a service must not rewrite a stored record carrying it while on an older version.

## v53.37.0 (2026-11-15)

Split tender: one POS sale paid with several tenders, as the owner approved on 2026-11-15. Every new field is optional and omitted when empty, every new value is added to an existing enum, and stored data and JSON are unchanged until a service writes the new fields. `PaymentMethod` gains no `split` or `mixed` value: the POS and Insights parse it as a closed enum, and `Order.payment_method` (and `OrderPaidEvent.method`) stays the sale's primary external tender. No data migration is needed.

- **Tender plan (Orders).** `Order.tender_plan` is an `order.TenderPlanSnapshot` (`plan_id`, `revision`, `parts`, and `frozen_at`, which is absent while the plan can still be revised). Each part is an `order.TenderPlanPart`: `part_id`, `tender_key` (the idempotency key the till collects the part under), `sequence`, `method`, `amount` (the exact share of the order the part settles), `amount_due` (what the till collects after cash rounding), optional `rounding_adjustment` (only on the one rounded cash part), `status`, optional `payment_id` and optional `cash_tender` (`OfflineCashTenderEvidence`: amount due, received and change). `order_enums.TenderPartStatus` is `pending`, `in_progress`, `captured`, `declined`, `cancelled` or `refunded`. A plan uses one currency, its sequences are exactly 1..n, and its parts' `amount` sum to `Order.total` less the gift-card redemptions and the points redemption; gift cards and points are never parts.
- **Payments.** `Payment` gains `tender_plan_id`, `tender_part_id`, `tender_key` and `tender_sequence` for a payment that collected a plan part; its `amount` is then the part's exact `amount`. `CustomerPaymentAllocation.tender_part_id` names the part on summary and receipt rows. `CustomerPaymentSummary.amount_remaining` is the server-side amount the order still owes, at exact minor units (a known zero once paid; absent when not computed).
- **Receipt rounding.** `ReceiptSnapshot.split_tender_cash_rounding` is a `receipt.SplitTenderCashRoundingSnapshot` (`order_total`, `non_cash_amount`, `exact_cash_amount_due`, `rounding_adjustment`, `cash_amount_due`, `increment_minor`, `mode`, `applied_at`, `tender_part_id`) for a split-tender sale whose cash part is rounded. `exact_cash_amount_due` is `order_total` less `non_cash_amount` (every non-cash part, gift card and points); `cash_amount_due` is that plus `rounding_adjustment` and equals the named part's `amount_due`. A receipt carries at most one of `cash_rounding`, `mixed_gift_cash_rounding` and `split_tender_cash_rounding`; the first two keep their meaning (all cash, and gift cards plus cash).
- **Per-part event.** `payment.part_recorded` v1 on the existing `payment-events` topic, carried by `payments.PaymentPartRecordedEvent` (`event_id`, `order_number`, `payment_id`, `method`, optional `provider`, `amount`, `tender_key`, `tender_sequence`, `order_settled`, `amount_remaining`, `occurred_at`). Payments emits one for every captured part of a POS split-tender order, the last one included (`order_settled` true, `amount_remaining` zero); Orders projects `partially_paid` from it. `payment.captured` keeps its meaning: it is emitted once, when the order is fully paid, with `amount` equal to the order total. Every `payment-events` subscriber must handle or explicitly acknowledge the new type before Payments emits it. Today Backend-Insights (`operationalTypeBelongsToTopic`) answers HTTP 400 to an unknown `payment-events` type, so Pub/Sub retries and dead-letters it, and Backend-Orders (`validSharedTopicPeerEvent`) accepts only its catalogued peer types; Orders will handle the new type itself. Both must be deployed before the Payments release that emits it. Backend-Notification already acknowledges unknown types.
- **Tender lists on existing events.** `PaymentCapturedEvent` and `PaymentCapturedEventV2` gain `tenders`, a list of `payments.CapturedTender` (`payment_id`, `method`, optional `provider`, `amount`). `OrderPaidEvent` gains `tenders`, a list of `orders.OrderPaidTender` (`method`, `amount`); `method` stays the primary tender. Both list every captured part of the plan in sequence order, without gift-card or points redemptions, and are omitted when the order was not split. `RefundCompletedEvent.payment_allocations` is a list of `payments.RefundPaymentAllocation` (`payment_id`, `method`, `amount`), one per payment the refund returned money through; money put back on gift cards stays in `gift_card_refund_amount`, so the rows sum to `amount` less that. Event versions are unchanged.
- **Register totals.** `SessionTotalsSnapshot.split_sale_count` counts the session's split-tender sales. `MethodTotal.count` is documented as counting payments (tender lines), not sales: a split sale counts once under each method it used.

Consumers that decode `Order`, `Payment`, `ReceiptSnapshot` or these events must take this version to see the new fields; older versions drop them silently, so a service must not rewrite a stored record carrying them while on an older version.

## v53.36.0 (2026-11-14)

One additive release for Supply, Payments and Orders. Every new field is optional and omitted when empty, every new value is added to an existing enum or event list, and stored data and JSON are unchanged until a service writes the new fields. No data migration is needed.

- **Shortage write-off beyond the release** ([Backend-Supply #434](https://github.com/Potato-Mart/Backend-Supply/issues/434)). When the order depot's own available figure before the settlement is zero or more, a `no_stock` settlement takes it to `min(0, before + released)`, writing off free units beyond the release from the depot's other sellable buckets (or the no-lot deficit); supporting depots are never written off. When that figure is negative, the existing pooled rule applies and nothing is written off beyond the release. `PackingShortageSettlement.written_off_beyond_release_base_units` records the units written off beyond the release; they are not part of `written_off_base_units`, and their movements are also listed in `write_off_movement_ids`. `PackingShortageSettlementReversal.write_off_beyond_release_restored_base_units` records how many of them a reversal put back; only the reversal that completes the settlement restores them. On that reversal the units kept written off are `written_off_beyond_release_base_units` minus `write_off_beyond_release_restored_base_units` (for example their location was counted since, or the settlement was made after mark-packed); they are not counted in `write_off_kept_base_units`, and `write_off_kept_reason` explains why when set.
- **Closed refund requests** ([Backend-Supply #433](https://github.com/Potato-Mart/Backend-Supply/issues/433)). Payments can publish `refund.request_closed` v1 on the existing `refund-events` topic, carried by `payments.RefundRequestClosedEvent` (`refund_request_id`, opaque `order_number`, `status` `rejected` or `cancelled`, `station`, optional `discrepancy_id`, `item_ids`, `closed_by`, `closed_at`, optional `market_code` and `country_code`). It is published when a pending refund request is rejected or cancelled without any refund being executed, and never announces money movement. `warehouse_enums.PackingShortageSettlementReversalCause` gains `refund_request_closed` for the settlement reversal Supply makes when a station request is closed. Every `refund-events` subscriber must handle or explicitly acknowledge the new type before Payments emits it. Today Backend-Orders (`validSharedTopicPeerEvent`) and Backend-Insights (`operationalTypeBelongsToTopic`, still on contract v39, so it must match the exact string `refund.request_closed`) answer HTTP 400 to an unknown `refund-events` type, so Pub/Sub retries and dead-letters it; both must acknowledge `refund.request_closed` and be deployed before the Payments release that emits it. Pricing and Notification already acknowledge unknown types.
- **Partial purchase-receipt reversal** ([Backend-Supply #431](https://github.com/Potato-Mart/Backend-Supply/issues/431)). `purchase_enums.PurchaseReceiptStatus` gains `PARTIALLY_REVERSED`, set only by the reversal command on a `CONFIRMED` receipt when some, but not all, received units have been reversed; the receipt becomes `REVERSED` once every unit is. `PurchaseReceiptItem` gains `reversed_composition` (the total reversed so far) and `reversals`, a list of `PurchaseReceiptItemReversal` (`reversal_id`, `composition`, `reason`, `reversed_at`, `reversed_by`). The receipt-level `reversed_at`, `reversed_by` and `reversal_reason` describe the reversal that completed the receipt; a partial reversal leaves them empty.
- **Purchase-order line replacement** ([Backend-Supply #432](https://github.com/Potato-Mart/Backend-Supply/issues/432)). `PurchaseOrderItem` gains `replaced_composition` (the total replaced so far), `replaces_item_id` (set on the line created by a replacement) and `replacements`, a list of `PurchaseOrderItemReplacement` (`id`, `replacement_item_id`, `replaced_composition`, `reason_code`, optional `note`, `replaced_by`, `replaced_at`). `purchase_enums.PurchaseOrderItemReplacementReason` is `WRONG_PRODUCT_ORDERED`, `WRONG_PRODUCT_RECEIVED`, `SUPPLIER_SUBSTITUTION` or `OTHER`. A line's outstanding quantity is ordered - received - replaced. For a correction of goods already received against the wrong line, `PurchaseReceiptItem.corrects_receipt_item_id` on the new receipt line names the source line, and the source line carries `corrected_by_receipt_item_id`.
- **Till gift-card sales** ([Backend-Orders #370](https://github.com/Potato-Mart/Backend-Orders/issues/370)). `Cart.gift_card_issues` is a list of `cart.CartGiftCardIssueLine` (`line_id`, `amount`, `customer_number`, `denomination_policy_version`, optional `bonus_amount_minor`, `added_by_user_id`, `added_at`). `Order.gift_card_issues` is a list of `order.OrderGiftCardIssue` (`line_id`, `item_id`, `amount`, optional `bonus_amount_minor`, `customer_number`, `denomination_policy_version`, optional `issuance_id` and `gift_card_code`, `status`, optional `failure_reason_code` and `issued_at`); it has no PIN field. `order_enums.GiftCardIssueStatus` is `pending`, `issued`, `failed`, `reversal_pending` or `reversed`. The `OrderItem` each issue names is a face-value line, outside the tax scope, that moves no stock and earns no points. Consumers that decode `Order` must take this version to see `gift_card_issues`; older versions drop the list silently.
- **Gift-card refunds.** `RefundCompletedEvent.gift_card_reversals` is an optional list of `payments.RefundGiftCardReversal` (`line_id`, `issuance_id`, `state`) for the sold gift cards a refund reversed; it is separate from `gift_card_refund_amount`, which is money put back on gift cards used to pay. `RefundFailedEvent.reason_code` is an optional Payments-owned code for the failure, for example `GIFT_CARD_ALREADY_USED`. Both `state` and `reason_code` are open codes.

## v53.35.0 (2026-11-13)

Supply can sell stock that is at or past its date mark, by policy. The owner decided on 2026-11-13 that such stock is sellable on every platform by default, for both `BEST_BEFORE` and `EXPIRY` marks, with a warning only; the policy exists to turn that off per market or per product. Everything here is additive and optional. No data migration is needed.

- **Policy.** `warehouse_enums.SellPastDateMarkPolicy`: `none`, `best_before`, `best_before_and_expiry`. It is the market default and the resolved value for one product in one market.
- **Product override.** `warehouse_enums.SellPastDateMarkOverride`: `inherit`, `none`, `best_before`, `best_before_and_expiry`. Supply stores it on its product record as `sell_past_date_mark`; absent means `inherit`.
- **Market policy.** `warehouse.MarketSalePolicy`: `market_code`, `sell_past_date_mark`, `stored` (false when the market has no saved policy and the value is Supply's default), `revision`, `history` and the audit fields.
- **Warning.** `warehouse.PastDateMarkNotice`: `kind`, `date_mark_at` and `timezone` of the earliest date mark already passed in the stock offered, and `past_date_base_units` where a quantity was requested. Supply returns it as `past_date_mark` and omits it when no past-date stock is involved. `product.SellingProduct` and `warehouse.InventoryLot` gain the optional `past_date_mark`. It is information for a warning, never a refusal.

Supply owns the default, the resolution order and validation.

## v53.34.0 (2026-11-13)

A recorded packing shortage can carry what Supply did to stock when the packing station refunded its units ([Backend-Supply #417](https://github.com/Potato-Mart/Backend-Supply/issues/417)). The addition is optional and omitted when empty, so stored data and JSON are unchanged until Supply writes it.

- **Settlement reason.** `warehouse_enums.PackingShortageSettlementReason`: `no_stock` (the goods are not there: the hold is released and stock the books still show is written off) and `overweight` (the goods are there but were not shipped: the hold is released).
- **Settlement record.** `fulfilment.PackingDiscrepancy.settlements` is a list of `PackingShortageSettlement`: `id`, `reason`, `refund_request_id`, `base_units` (sent by the station), `settled_base_units` (counted against the remaining shortage), `status` (`warehouse_enums.PackingShortageSettlementStatus`: `applied`, `deferred`, `reversed`), `deferred_reason`, `released_base_units`, `written_off_base_units`, `write_off_movement_ids`, `depot_available_before_base_units`, `depot_available_after_base_units`, `packed_at_settlement`, `settled_by`, `settled_at`, `reversed_base_units`, `released_reversed_base_units` and `reversals`.
- **Reversal.** `PackingShortageSettlementReversal` records settled units a later packing write took back: `base_units`, `cause` (`warehouse_enums.PackingShortageSettlementReversalCause`: `withdrawal`, `scan`, `progress`, `superseded`), `released_base_units`, `write_off_restored_base_units`, `write_off_kept_base_units`, `write_off_kept_reason`, `write_off_reversal_movement_ids`, `refunded_but_shipped`, `reversed_by` and `reversed_at`.

The discrepancy keeps kind `shortage`, and its compositions, withdrawals and remaining base units are unchanged: the units still settled (`settled_base_units` minus `reversed_base_units`) never exceed the remaining shortage. Supply owns validation. Consumers that compare discrepancies must not treat `settlements` as part of a shortage's identity. No data migration is needed.

## v53.33.0 (2026-11-13)

`PurchaseOrderItem.expected_date_mark` is the date mark the buyer expects the goods of a purchase-order line to carry, known before arrival. It is a `warehouse.InventoryDateMark` (`kind`, `date_mark_at`, `timezone`), the same type as `PurchaseReceiptItem.date_mark`, and is omitted when not given. It only informs receiving: the date mark of the stock is still the one recorded on the receipt line, and a receipt line keeps its own value when the expected one changes later. [Backend-Supply #414](https://github.com/Potato-Mart/Backend-Supply/issues/414)

Supply owns validation of the field. No data migration is needed.

## v53.32.0 (2026-11-12)

Optional fields and records for staff order overrides, payment corrections, unblocked warehouse shipping, carrier switching and lot repair. Every addition is optional and omitted when empty, so stored data and JSON are unchanged until a service writes them.

- **Order status history.** `order.StatusHistory` gains `kind` (`order_enums.StatusHistoryKind`: `override`, `payment_correction`; empty for an ordinary transition), `reason_code` (open, service-owned code, for example `PAYMENT_CORRECTION`) and `changes`, a list of `security.HistoryChange` (`field`, `from_value`, `to_value`) with the before and after values the entry applied.
- **Staff delivery override.** `courier_enums.DeliverySlotSourceStaffOverride` (`staff_override`) marks a delivery selection staff replaced on an existing order.
- **Payment correction.** `payment.Payment.correction` is a `PaymentCorrectionSummary` with `count`, `last_corrected_at`, `last_corrected_by` (`security.ActorRef`), `original_amount`, `original_method` and `warnings` (`payment_enums.PaymentCorrectionWarning`: `gateway_amount_unchanged`, `terminal_amount_unchanged`, `wallet_ledger_unchanged`). A correction changes only the Payments record; the warnings name the systems staff must reconcile separately.
- **Shipment warnings.** `fulfilment.OutboundShipment.warnings` is a list of `ShipmentWarning` with `code` (`warehouse_enums.ShipmentWarningCode`: `carrier_cancellation_required`, `order_unpaid`), `message`, `manual_action_id`, `carrier_code`, `carrier_reference` and `created_at`. Warnings never block dispatch.
- **Carrier manual actions.** New `courier.CarrierManualAction` records carrier-side work staff must do by hand after a carrier switch: order, shipments, depot scope, `kind` (`courier_enums.CarrierManualActionKind`: `cancel_booking`), `status` (`courier_enums.CarrierManualActionStatus`: `open`, `resolved`), the booking's company and carrier reference, the source attempt, `cause` (`courier_enums.CarrierCancellationOutcome`), the cancel error, the switch reason and replacement company, and the resolution.
- **Booking supersession.** `courier.CarrierBookingAttempt.supersession` is a `CarrierBookingSupersession` with `at`, `by`, `reason`, `replacement_company`, `cancellation_outcome` (`courier_enums.CarrierCancellationOutcome`: `cancelled`, `already_cancelled`, `not_configured`, `failed`, `unreachable`) and `manual_action_id`. The attempt keeps its own outcome; no booking outcome value is added.
- **Lot received cause.** `InventoryLotReceivedEvent` gains `cause` (`supply_enums.InventoryLotReceivedCause`: `receipt`, `lot_split`, `lot_reassignment`, `count_gain`, `pos_add_back`) and `origin_lot_id`. An absent cause comes from an older publisher and means a receipt.

Orders, Payments and Supply own validation of these fields. No data migration is needed.

## v53.31.0 (2026-11-11)

`wholesale.OrganisationAccess` can represent a staff-managed member before they have a user account. It serializes `staff_managed` when true and omits an empty `user_id`. Linked grants keep serializing their user ID. Consumers should treat a missing user ID and an empty user ID alike. The access ID and billing account ID remain present before and after linking. [Backend-Customers #190](https://github.com/Potato-Mart/Backend-Customers/issues/190)

## v53.30.0 (2026-11-11)

Optional fields for Supply's handheld arrival, location and draft work. Every addition is optional and omitted when empty, so stored data and JSON are unchanged until Supply writes them.

- **Location capacity and area.** `warehouse.StockLocation.capacity_cartons` (whole-case capacity; absent means unlimited, a set value is at least 1) and `category` (short free-text area label, for example "飲料區").
- **Warehouse arrival confirmation.** `PurchaseOrder.warehouse_confirmed_at` and `warehouse_confirmed_by` record that the warehouse acknowledged the order's physical arrival. The acknowledgement has no stock effect and is distinct from `confirmed_at`, the supplier confirmation.
- **Case plan.** `PurchaseOrderItem.case_plan` is a list of `PurchaseOrderCasePlanEntry` (`supply/procurement`) with `depot_code` (blank means the order's depot), `location_code` and `cartons` (at least 1): the pre-arrival plan of how many cartons of the line go to which case location.
- **Draft item expiry month and move.** `WMSDraftItem.expiry_month` (`YYYY-MM`, operator-entered, used to pick a lot; distinct from `observed_date_mark`) and `move`, a `WMSDraftItemMove` (`supply/warehouse`) with `key` (fixed idempotency code assigned on first submit), `step` (`warehouse_enums.WMSDraftItemMoveStep`: `PENDING`, `MOVED`, `DONE`) and `request` (the body sent to the stock transfer or package conversion route, carried as open `metadata.Metadata`; the contract does not describe its keys).
- **Origin lot.** `InventoryLot.origin_lot_id` is set on a lot split off from a received lot at put-away, so receipt, purchase-order, supplier and cost linkage can be traced to the origin lot.

Supply owns validation of these fields. No data migration is needed.

## v53.29.0 (2026-11-10)

Location storage type with a goods pool, and purchase-receipt reversal values (Potato-Mart/Backend-Supply#320–#330 and the goods-pool effort).

- **Location storage type.** `warehouse.StockLocation.storage_type` is now `warehouse_enums.LocationStorageType` (`AMBIENT`, `CHILLED`, `FROZEN`, `MIXED`). The first three share their wire values with `classification_enums.StorageType`, so stored data and JSON are unchanged. `MIXED` is location-only: Supply reserves it for its system goods pool (`SYS-GOODS-POOL`, "received, not put away yet"), which accepts stock of any product storage type. Products, SKUs, packages, receipt lines, containers and support-link receiving locations keep `classification_enums.StorageType`, so a product can never be `MIXED`. Go consumers that assign a `classification_enums.StorageType` to `StockLocation.StorageType` must convert; no other service reads the field.
- **Receipt reversal (adopted by Supply in a later release).** `purchase_enums.PurchaseReceiptStatusReversed` (`REVERSED`), `warehouse_enums.InboundReceiptStatusReversed` (`reversed`), `warehouse_enums.StockMovementTypeReceiptReversal` (`RECEIPT_REVERSAL`), and optional `PurchaseReceipt.reversed_at`, `reversed_by` and `reversal_reason`. Only Supply's reversal command sets these values.

No data migration is needed.

## v53.28.0 (2026-11-09)

Supporting-depot receiving locations by storage type (Potato-Mart/Backend-Supply supporting-depot effort). A supporting depot can hold ambient, chilled and frozen stock, so one receiving location per link would put frozen stock in an ambient location. `DepotSupportLink.receiving_location_code` (added in v53.27.0 and never adopted by any service) is replaced by `receiving_locations`, a list of `DepotSupportReceivingLocation` (`supply/warehouse`) with `storage_type` (`classification_enums.StorageType`: `AMBIENT`, `CHILLED`, `FROZEN`) and `location_code`, the standard shop location that receives stock of that storage type. Supply validates that each location is a standard location at the shop with the matching storage type and that a storage type appears at most once, and never moves supporting-depot stock of a storage type that has no receiving location. No service consumed v53.27.0's `receiving_location_code`, so no data migration is needed; adopt v53.28.0 instead of v53.27.0.

## v53.27.0 (2026-11-09)

Supporting depots and shop refill levels (Potato-Mart/Backend-Supply supporting-depot effort). `DepotSupportLink` (`supply/warehouse`) marks one depot as a supporting depot of one shop depot inside one market: `shop_depot_code`, `support_depot_code`, `market_code`, `priority` (ascending, the lowest value is used first, unlike coverage-rule priority), `receiving_location_code` (the shop location that receives stock moved from the supporting depot), `is_active`, `effective_from`, optional `effective_to`, and the shared audit fields. A shop may have any number of supporting depots and a supporting depot may support several shops; both depots must service the market. A supporting depot has no customers of its own, so Supply offers its sellable stock only through the shops it supports and keeps Orders, Pricing and Payments seeing the shop depot. `ShopRefillLevel` (`supply/warehouse`) is the min/max policy for one product at one shop depot in base units: `shop_depot_code`, `sku_code`, `min_base_units`, `max_base_units`, `is_active`, and the shared audit fields; Supply refills the shop from its supporting depots in whole cases when free stock falls below the minimum. Supply owns validation, ordering, persistence and the stock movements. The change is additive: no existing model, event or enum value changes, and no data migration is needed. Consumers need no action until they read the new records through Supply's admin API.

## v53.26.0 (2026-11-07)

Membership tier change event (Potato-Mart/Backend-Pricing#326). `membership.tier_changed` (`MembershipTierChangedEvent`, `pubsub/pricing`) is Pricing's fact that a customer's effective membership tier changed, published on the existing `storefront-events` topic beside `promotion.changed` and `coupon.changed`, and consumed by Customers for its tier projection. The event type is registered at `v1`, and the envelope AggregateID is the customer number. Fields: `customer_number` and `country_code` (`geography.CountryCode`, the country membership tier group), both required; `tier_key` and `previous_tier_key`, always present and `null` when the customer has, or had, no effective tier; `revision`, which starts at 1 and increases monotonically per customer, so a consumer ignores a delivery whose revision is not greater than the one it stored; `reason`; and `changed_at` (UTC). `MembershipTierChangeReason` (`pricing/membership/membership_enums`) is new, with `spend`, `refund`, `assignment`, `enrolment` and `reconcile`. The fact carries no spend, money, points, benefits, actor or contact data. Pricing owns qualification and validation. The `EventTopic` documentation now says `storefront-events` also carries membership tier changes, which name the customer. The change is additive: no existing model, event or enum value changes, and no data migration is needed. Consumers that reject unknown event types on `storefront-events` (Customers, Notification, Pricing) must acknowledge or handle `membership.tier_changed` before Pricing publishes it.

## v53.25.1 (2026-11-07)

Documentation-only patch (Potato-Mart/Backend-Pricing#289). `PromotionGiftOption.unit_price` is the add-on price per base unit of the gift SKU, matching how Pricing charges an add-on line (price x base units); v53.25.0 described it as a per-package price. No field, type, event or enum changes.

## v53.25.0 (2026-11-07)

POS gift candidates and legacy gift card migration (Potato-Mart/Backend-Pricing#289, Potato-Mart/Backend-Pricing#307). `PromotionProgress` (`pricing/promotion`) gains optional `gift_options` and `gift_decision`, present only for gift-type relations (`spend_gift`, `addon_purchase`, `bogo`), so a till offers exactly the SKUs Pricing can award instead of guessing from catalogue displays. `PromotionGiftOption` is new: `sku_code`, optional `package_option` (`common/packaging.PackageOptionRef`, the authored package the gift is given in), `max_base_units` and optional `unit_price` (the add-on price per base unit; omitted for a free gift). `PromotionGiftDecision` is new: `requires_staff_decision` (staff must accept or decline the gift) and `max_gift_base_units`. `GiftCardIssuanceSource` (`pricing/wallet/wallet_enums`) gains `legacy_migration`: stored value carried over from the retired point-of-sale system, which is neither a purchase here nor value the business gave away; it appears on `wallet.gift_card_issued` (`GiftCardIssuedScopedEvent`). The change is additive: new fields are omitted when absent and no data migration is needed. Consumers that check `GiftCardIssuanceSource.IsValid()` (Notification, Orders) must accept `legacy_migration` before Pricing issues a migrated card, and consumers that decode `PromotionProgress` into this type must take this version to pass the new fields through.

## v53.24.1 (2026-11-07)

The `PackingFact` (`analytics.packing_fact`) FactID now includes the fulfilment generation: `packing:{order_number}:{fulfillment_generation}:{reopen_cycle}:{stage}` (Potato-Mart/Backend-Supply#298). An order edit starts a new fulfilment generation whose re-pack can reuse the same reopen cycle, so the v53.24.0 format could give two different facts the same FactID. Supply has not published the fact yet, so no stored fact changes. Only the documentation and its example change: no field, type, event version or enum changes, and no data migration is needed.

## v53.24.0 (2026-11-06)

Fulfilment analytics facts and the retired workforce role keys (Potato-Mart/Backend-Supply#298, Potato-Mart/Backend-Supply#288, Potato-Mart/Backend-Shared-Contract#147 part 1). `analytics.packing_fact` (`PackingFact`, `pubsub/supply`) is Supply's immutable fact for one packing stage of one packing cycle, published on `fulfilment-events` when an order is marked packed: `fact_id` (`packing:{order_number}:{reopen_cycle}:{stage}`), `order_number`, `fulfillment_generation`, `reopen_cycle`, optional `market_code` and `depot_code`, `stage` (`PackingStageGroup`, new in `pubsub/supply/supply_enums`: `AMBIENT_CHILLED`, `FROZEN`), optional `packed_by`, optional server-time `started_at` (first scan of the stage in the cycle) and `completed_at` (first label print in the cycle), `packed_at`, `package_count`, `lines` (`PackingFactLine`: `order_item_id`, `sku_code`, `storage_type`, `total_base_units`) and `storage_totals` (`PackingFactStorageTotal`: `storage_type`, `total_base_units`, `line_count`), which keeps ambient and chilled units of the shared stage apart. A reopen starts a new cycle and so new facts; a consumer counts the latest cycle of an order. `analytics.picking_fact` (`PickingFact`, `pubsub/orders`) is Orders' immutable fact for one order's picking in one fulfilment generation, published on `order-events` when packing starts: `fact_id` (`picking:{order_number}:{fulfillment_generation}`), `order_number`, `fulfillment_generation`, optional `market_code`, `depot_code` and `buyer_type`, optional `picking_started_at` (picking list printed), `picking_completed_at` (packing started), `lines` (`PickingFactLine`: `order_item_id`, `sku_code`, `ordered_base_units`, `picked_base_units`, `shortage_base_units`) and optional `pickers` (`PickingFactPicker`: `role`, `picker_subject`, optional `started_at` and `completed_at`, optional `lines` of `PickingFactPickerLine`), present only for PDA picking assignments. Both event types are registered at `v1`. `RetiredUserRole` (`identity/authorisation/role_enums`) is new and lists the workforce role keys retired before the six-rank model (`admin`, `warehouse`, `cashier`, `sales`, `customer`), mirroring Identity's owner-defined role deny list; its `IsValid` reports that a key IS retired, so a backend accepts an owner-defined control-portal role key only when it is not. The `RoleCode` documentation now says control-portal keys are built-in or owner-defined. The change is additive: no existing model, event or enum value changes, and no data migration is needed. Consumers that reject unknown event types on `fulfilment-events` or `order-events` must acknowledge or handle the new types before their producers publish them.

## v53.23.0 (2026-11-06)

A cart-level manual discount for the POS Discount sheet (Potato-Mart/Backend-Orders#329, Potato-Mart/Backend-Pricing#315). Pricing is the only price authority: it applies the discount to merchandise after both promotion stages and after the coupon, which is valued on the pre-discount basis, and never to shipping. It allocates the applied amount onto the line snapshots and their tax. `ManualDiscountMode` (`pricing/quote/quote_enums`) is new, with `percent`, `amount` and `set_total`. `CartManualDiscountEvidence` (`pricing/quote`) is new Pricing-owned evidence: `mode`; exactly one requested value for the mode, `percent_basis_points` (10000 is 100%), `requested_amount` or `target_total`; `pre_discount_total`, the gross merchandise total after promotions and the coupon; `applied_amount` and `applied_tax`; optional `coupon_code` and `coupon_amount`; `reason_code` (a deliberately free-form, service-validated string), optional `reason`, `actor_user_id` and `applied_at`. `ManualDiscountLineAllocation` (`allocated_gross`, `allocated_tax`) is new, and `PriceSnapshot` gains optional `manual_discount` with a line's share; the share is folded into the line's `discount_amount`, `taxable_base`, `tax`, `tax_amount`, `line_total` and every source and unit allocation, so existing reconciliation holds; `Order.discount_amount` likewise includes the applied amount. `Order` gains optional `manual_discount` (`CartManualDiscountEvidence`) after `discount_amount`. `Cart` gains optional `manual_discount` (`CartManualDiscountSelection`, new: `mode`, `percent_basis_points`, `requested_amount` or `target_total`, `reason_code`, optional `reason`, `actor_user_id`, `set_at`), the staff request Orders keeps and forwards to Pricing. `ReceiptSnapshot` gains optional `manual_discount` (`ReceiptManualDiscount`, new: `mode`, `reason_code`, optional `reason`, `amount`), which never names the staff member. `SessionTotalsSnapshot` gains optional `manual_discount_total` and `manual_discount_count` for X/Z reports. Services own validation, authority checks and routes. The change is additive: every new field on an existing model is omitted when absent, so existing JSON is unchanged and no data migration is needed. Consumers that decode these models strictly must accept the new fields before Pricing, Orders or Payments send them.

## v53.22.0 (2026-11-06)

`Role.Rank` (`identity/authorisation`) now carries a custom role's rank (Potato-Mart/Backend-Shared-Contract#144). Built-in roles keep 1 (`superAdmin`) through 6 (`warehouseOperator`); an owner-defined custom role carries the rank its owner assigned, 2 or higher, which Backend-Identity requires on create, keeps strictly below the creator's rank, stores and enforces (Potato-Mart/Backend-Identity#152). A lower rank is more privileged. `rank` is omitted only for a legacy custom role written without one. The contract stays model-only and Identity owns the validation. Only the field's documentation changes: its type, JSON name and `omitempty` are unchanged, no other model, event or enum changes, and no data migration is needed. Consumers that assumed custom roles never carry `rank` must accept it once Identity returns it.

## v53.21.0 (2026-11-06)

`ProductSelectionKind` gains `showcase`: a product selection presented as one of the storefront Home theme boxes, ordered by `display_order` (Potato-Mart/Backend-Supply#282). Supply serves it like `section` (published only, a cover and at least one product to publish, no icon). The change is additive: no model, event or existing enum value changes, and no data migration is needed. Consumers that decode `ProductSelectionKind` strictly must accept the new value before Supply serves it.

## v53.20.0 (2026-11-05)

`PromotionPublication` (`pricing/promotion`) is new: Pricing's canonical, customer-safe publication state for one promotion, observed at `observed_at`. It carries `promotion_id`, `published`, `revision` and `observed_at`, plus optional `market_code`, `campaign_code`, `audience` (`marketing/audience.Audience`), `starts_at`, `ends_at` and `timezone`. `revision` equals `Promotion.revision` and the `revision` of the `promotion.changed` event (`PromotionChangedEvent`) for the same publication. `published` is the promotion's lifecycle publication state after campaign applicability, so a promotion whose linked campaign is not applicable reads as unpublished. `starts_at` and `ends_at` are the effective UTC window, start inclusive and end exclusive; an absent bound is unbounded on that side, and `timezone` is the scheduling timezone for display only. The record never carries promotion rules, terms, usage counters or customer data. It lets consumers such as Notification read a promotion by ID and confirm that a `PromotionChangedEvent` is still current and unexpired before bulk fan-out (Potato-Mart/Backend-Notification#94); Pricing owns the read route. The change is additive: no existing model, event or enum changes, and no data migration is needed.

## v53.19.0 (2026-11-03)

`Campaign` gains optional `card_media` (`security.ObjectMedia`: `code`, optional `url`), placed after `media`: the campaign's 9:16 portrait artwork for the iOS and Android apps' Home "Featured campaigns" cards. It is campaign-level, not a placement, and is independent of `media`, the 16:9 cover; apps fall back to `media` when `card_media` is absent. Customers stores and serves it, Admin-Web uploads it and the apps read it. `CampaignChangedEvent` is unchanged and, like `media`, never carries it; consumers refetch the campaign. The field is omitted when absent, so existing JSON is unchanged and no data migration is needed. Consumers that decode `Campaign` strictly must accept the new field before Customers sends it.

## v53.18.0 (2026-11-03)

`PaymentReference` gains optional `bank_transfer` (`BankTransferPaymentReference`), the staff confirmation of a payment the customer made by bank transfer at the till: optional `payer_reference`, optional `customer` (`BankTransferCustomer`: the embedded `PartyRef` fields `id`, `code`, `name`, `phone`, `email`, plus optional `customer_number`), `transfer_amount`, `confirmation_status`, optional `evidence` (`BankTransferEvidence`: `code`, `mime_type`, `sha256`, `captured_at`, `captured_by`), `confirmed_at` and `confirmed_by`. `confirmation_status` uses the new `BankTransferConfirmationStatus` enum (`confirmed_full`, `confirmed_partial`). Both values complete the payment for the full amount due; `confirmed_partial` flags a transfer whose evidence did not show the full amount so finance can follow it up, and never leaves a balance outstanding. Evidence `code` is the Payments-owned media code of a private stored object that Payments verified by size and SHA-256 when it was finalized; clients obtain short-lived download URLs from Payments and never receive public URLs. The evidence key is `code`, not the retired `media_code`. `RegisterSession` gains optional `sequence`: a register has at most one OPEN session at a time and may run several sequential sessions per business date, numbered from 1, so (`register_id`, `business_date`, `sequence`) is the session's natural key. Records written before this release omit `sequence` and are the first session of their business date; Payments backfills `sequence` 1 for them. All additions are omitted when absent, so existing JSON is unchanged. Consumers that decode these models or the enum strictly must accept the new fields and values before Payments sends them, and consumers that assumed one session per register per business date must key sessions by id or by the new natural key.

## v53.17.0 (2026-11-01)

`SaleEligibilitySnapshot` gains optional `pos_deficit` (`POSDeficitEligibility`: `deficit_location_code`, `package_option`, `handling_unit`, `units_per_package`, `short_package_count`, `short_base_units`). Supply sets it only when a POS line is eligible with a deficit at a depot that has a configured POS deficit location; the short quantity is booked against that location when the sale settles. It asserts neither a reservation nor future stock, and the snapshot's `validity_token` still governs revalidation. `SaleEvidence` gains the optional `non_stock` variant (`NonStockSaleEvidence`: `sku_code`, `market_code`, optional `depot_code`, `open_price`, `package_option`, `handling_unit`, `package_count`, `units_per_package`, `base_units`, `listing_revision`, `evidence_token`, `valid_until`, `captured_at`), mirroring the wholesale backorder evidence, for SKUs sold without physical inventory such as the open-price placeholders `OPEN0001` to `OPEN0020`. A non-stock line never reserves, stages or settles stock; `open_price` marks a placeholder whose price is entered at sale time. Exactly one `SaleEvidence` variant is still required. All additions are omitted when absent, so existing JSON is unchanged and no data migration is needed. Consumers that decode these models strictly must accept the new fields before Supply sends them.

## v53.16.0 (2026-11-01)

Payments can publish `refund.alternative_offered` v1 on the existing `refund-events` topic, carried by `RefundAlternativeEvent` (`refund_request_id`, `proposal_revision`, opaque `order_number`, optional `customer_id` and `retail_customer_number`, optional `locale`, `lines` of `RefundAlternativeLine` (`original_line_ref`, optional `original_sku_code`, `alternative_sku_code`, optional `alternative_name`, `quantity`, `unit_price`), `original_payable` and `proposed_payable` in one currency, optional `contact_note`, optional `market_code` and `country_code`, optional `offered_by`, and `offered_at`). It is published when staff record an alternative on a pending refund request, before any refund is executed, and never announces money movement. One event is published per revision; consumers treat a lower revision for the same request as obsolete and suppress its queued delivery. Staff record the customer response; there is no customer acceptance endpoint. Stock is not reserved by the proposal. Existing event types, payloads and JSON are unchanged and no data migration is needed. Every refund-events subscriber must handle or explicitly acknowledge the new type before Payments emits it; Payments keeps emission behind a configuration switch until then.

## v53.15.0 (2026-11-01)

`Order` gains optional `production_date` (`temporal.Date`), the depot intake (production) date that Orders computes at order time from its preparation rules; Supply uses it when booking the carrier. `CarrierBookingSummary` gains the values actually sent to the carrier in the latest booking, after any retry edits, written back onto the shipment: optional `delivery_date`, `intake_date`, `time_window` (`CarrierBookingTimeWindow`, wall-clock times in the delivery (recipient's) timezone), `box_count`, `delivery_type` and `instructions`. An absent value was not sent; a present empty `delivery_type` or `instructions` was sent empty. `PackingDiscrepancyWithdrawalMethod` gains `reinstate`: a reinstate entry re-records previously withdrawn units that never arrived as missing again. `withdrawn_base_units` stays positive for every method, so a shortage's remaining base units are its recorded base units minus the `command` and `scan` withdrawals plus the `reinstate` entries. All additions are omitted when absent, so existing JSON is unchanged and no data migration is needed. Consumers that decode these models or the withdrawal method strictly must accept the new fields and value before a producer sends them; consumers that compute remaining shortages must add reinstate entries back rather than subtracting them.

## v53.14.0 (2026-11-01)

Supply can record carrier bookings with `CarrierBookingAttempt` in the courier package. One attempt books one carrier job for an order and covers all of its shipments: `id`, `order_number`, `shipment_ids`, `delivery_company` (`DeliveryCompanyRef`, whose `revision` freezes the configuration used), `outcome`, optional `carrier_reference`, optional `request_summary`, optional `error_code`, `error_fields` and `error_message`, optional `override_reason`, optional `edits`, `sandbox`, `attempted_by`, `attempted_at` and optional `resolved_at`, plus the standard audit fields and `DataProtectionFields` labels. A retry is a new attempt. `outcome` uses the new `CarrierBookingOutcome` enum (`pending`, `booked`, `already_booked`, `rejected`, `unreachable`), and `error_code` uses the new provider-neutral `CarrierBookingErrorCode` enum (`invalid_address`, `invalid_contact`, `duplicate_job`, `invalid_date`, `invalid_parcel`, `auth_failed`, `rate_limited`, `timeout`, `unsupported_area`, `carrier_error`); raw carrier codes are not wire values. `timeout` accompanies the `unreachable` outcome: the carrier may or may not have received the request, so the sweeper re-checks the attempt. `request_summary` is a list of redacted, non-secret `CarrierBookingRequestSummaryEntry` (`key`, `value`) facts, never credentials, sensitive configuration values or the raw provider payload. `override_reason` records why staff booked a carrier other than the one on the accepted delivery selection. `edits` (`CarrierBookingEdits`) holds the values staff changed before a retry: `intake_date`, `delivery_date`, `time_window` (`CarrierBookingTimeWindow`: optional `from_time` and `to_time`, wall-clock times in the delivery (recipient's) timezone; a window edit may be one-sided, and a missing side keeps the value originally sent), `box_count`, `instructions` and the free-text `delivery_type`. An absent edit was not made; a present empty `instructions` or `delivery_type` clears that value. Edits do not rewrite the order's delivery selection. `sandbox` attempts never book a real job. The record may hold personal data and is labelled through `DataProtectionFields`. `OutboundShipment` gains optional `recipient` (`party.Recipient`), the delivery contact handed to the carrier, and optional `latest_carrier_booking` (`CarrierBookingSummary`: `attempt_id`, `outcome`, optional `carrier_reference`, `outcome_at`), which every shipment covered by the order's latest attempt carries. `outcome_at` is the attempt's `resolved_at` once resolved, otherwise its `attempted_at`. A shipment carrying a recipient or address must set `contains_pii`. `PackingDiscrepancy` gains optional `withdrawals` (`PackingDiscrepancyWithdrawal`: `withdrawn_base_units`, `method`, `withdrawn_by`, `withdrawn_at`), with `method` using the new `PackingDiscrepancyWithdrawalMethod` enum (`command`, `scan`). A shortage's recorded base units are the requested minus the observed composition's `total_base_units`; its remaining base units are the recorded base units minus the sum of `withdrawn_base_units`. All additions are omitted when absent, so existing JSON is unchanged and no data migration is needed. Consumers that decode these models or enums strictly must accept the new fields and values before Supply sends them.

## v53.13.0 (2026-11-01)

Supply can publish `catalog.product_status_changed` v1 on the existing `catalog-events` topic, carried by `CatalogProductStatusChangedEvent` (`sku_code`, optional `previous_status`, `status`, `previous_revision`, `revision`, `changed_at` and optional `changed_by`). The statuses use the existing `ProductStatus` enum; `previous_status` is omitted on a product's first status write. `revision` is the product revision produced by the status write and `previous_revision` the revision it replaced; consumers apply the event only when it is newer than the revision they hold. The event describes admin lifecycle state only, not stock availability or a market listing status. `StockMovementType` gains `LOT_REASSIGNMENT`: one movement that moves base units from one lot's bucket to another lot's bucket at the same location and package grain. It is value-neutral; the source lot's unit cost carries across. `StockMovement` gains no fields: `lot_id` is the source lot and the destination lot is identified through `destination_bucket_id`. Existing event types, payloads, movement types and JSON are unchanged, and no data migration is needed. Consumers that validate event types or movement types strictly must accept the new values before Supply emits them.

## v53.12.0 (2026-11-01)

Receipt evidence can separately describe a gift-card and residual-cash sale, including its exact residual and market rounding adjustment. It is mutually exclusive with the existing all-cash snapshot, which retains its meaning. The new record does not cover points or other tender splits. Orders, Payments and all affected consumers must adopt and validate the new evidence before it is emitted; this model does not activate a checkout or change refund behavior.

## v53.11.0 (2026-11-01)

`SellingPromotionDisplay` gains optional `terms` (`SellingPromotionTerms`), and `SellingPriceOffer.promotions` gains it through the same type, so POS and storefront displays can show the deal itself: `qualifier_base_units`, `gift_base_units`, `base_units_per_award`, `minimum_order_amount`, `addon_package_price`, `bundle_package_price`, `discount_basis_points`, `discount_amount`, `fixed_package_price`, `maximum_applications_per_customer`, `group_package_count` and `gift_tiers` (`SellingPromotionGiftTerms`). `qualifier_base_units` counts paid units only; the free units are extra, so a same-SKU Buy 1 get 1 is qualifier 1, gift 1. `base_units_per_award` is how many units the cart needs to earn one award: qualifier plus gift on a same-SKU BOGO (Buy 1 get 1 = 2, Buy 2 get 1 = 3), and the qualifier alone on a cross-SKU BOGO. Clients use it rather than deriving it. These are display facts, never executable rules, and they carry no rule ids, priorities, stacking or usage counts. All additions are omitted when absent, so existing JSON is unchanged and no data migration is needed. Consumers that decode these models strictly must accept the new field before a producer sends it.

## v53.10.0 (2026-11-01)

`SellingProduct` gains optional `expiry_date`, reusing `warehouse.InventoryDateMark` (`kind`, `date_mark_at`, `timezone`) so storefront, app and POS product displays can show a best-before or use-by date. `kind` uses the existing `InventoryDateMarkKind` enum: `BEST_BEFORE` for quality dates and `EXPIRY` for use-by or safety dates. The field is display-only and is omitted when absent, so existing JSON is unchanged and no data migration is needed. The owning backend chooses which lot's date mark to show; `SaleEligibilitySnapshot` remains the quote-time stock evidence. Consumers that decode `SellingProduct` strictly must accept the new field before a producer sends it.

## v53.9.0 (2026-11-01)

Pricing can attribute savings to promotions and report how far a cart is from one, using `PromotionSaving`, `PromotionProgress`, `PromotionMissingQualifier` and the closed `PromotionProgressStatus` enum. `PromotionApplication` gains optional `names`, `SellingPromotionDisplay` gains optional `required_quantity`, `member_sku_codes` and `member_series_keys`, and `Order` gains optional `promotion_savings`. All additions are omitted when absent, so existing JSON is unchanged. `potential_saving` is indicative: stock, limits and other offers may change it. Consumers that decode these models strictly must accept the new fields before a producer sends them.

## v53.8.0 (2026-10-30)

Promotion stages may describe unit contributions derived from authenticated settled-before and settled-after prices. Consumers must validate complete peers, lineage and reconciliation before using this optional evidence.

## v53.7.0 (2026-10-30)

Mixed-source quotes may carry negotiated ordered promotion-stage evidence, and added amendment lines may carry a separately bound administrative discount witness. Version 2 global witnesses bind the authenticated predecessor administrative wrapper. These optional fields preserve legacy JSON; consumers must verify complete source, group, rounding, and predecessor proofs before use. Refund policy remains transaction-owned.

## v53.6.0 (2026-10-30)

Mixed-source amendments may bind a complete global administrative-discount witness and per-line tax-group carry and allocation proofs. Consumers must persist the authoritative priced-line and discount wrappers, authenticate each predecessor, and independently verify all-line allocation, bucket arithmetic and the global witness hash. The fields are additive and do not change legacy JSON when absent.

## v53.5.0 (2026-10-30)

Mixed-source amendments may identify predecessor-authenticated inherited physical rounding evidence. Consumers must validate the immutable predecessor and selected unit lineage; aggregate sentinels describe sums of retained physical pennies, while signed accounting adjustments remain separate. Existing JSON is unchanged when the mode is absent.

## v53.4.0 (2026-10-30)

Mixed-source amendment tax adjustments can retain the original one-based source-unit tie-break anchor, including for a treatment with no physically retained unit. The optional field preserves existing JSON. Consumers must authenticate the anchor against predecessor evidence before accepting repeated amendments.

## v53.3.0 (2026-10-30)

Mixed-source price evidence may carry versioned per-unit money runs and a separately bound, signed accounting adjustment for retained amendments. The fields are optional and preserve existing JSON when absent. Services must negotiate the new format, validate predecessor selections and arithmetic, and persist its evidence before emitting or accepting it. Existing transaction and refund allocation policies remain service-owned.

## v53.2.0 (2026-10-30)

Price snapshots can optionally describe a versioned mixed-source allocation with frozen per-range price, promotion, rounding and tax evidence. The legacy single-source JSON remains unchanged when these fields are absent. Consumers must explicitly negotiate support and preserve the allocation evidence before a provider emits a mixed-source snapshot; transaction and refund services retain ownership of their existing policies.

## v53.1.0 (2026-10-30)

Selling-price promotion displays may identify the corresponding storefront promotion and carry an optional typed percentage, amount-off or fixed-price value. The additions are optional and preserve existing JSON fields; services remain responsible for eligibility and value validation. Pricing and Supply must adopt the released contract before those values reach storefront consumers.

## v53.0.0 (2026-10-30)

- Remove the picking-completed and partial fulfilment statuses and the independent picking completion timestamp. Packing records retain missing-item evidence.

## v52.0.0 (2026-10-29)

The `inventory.pos_sale_committed` event uses v3 and adds an unallocated no-lot physical variant with the actual source bucket ID. Physical stock without lot or return identity must not be represented as a deficit or an unidentified return. Its cost is valued only when the actual issue cost is verified; otherwise it remains unresolved. Producers and consumers must validate exactly one evidence variant and upgrade together. The packing model is unchanged.

## v51.0.0 (2026-10-29)

Reservation allocations and `inventory.sold` carry explicit known-lot, unknown-return or unallocated no-lot physical evidence. An unallocated no-lot variant binds the actual original allocation bucket and never invents a receipt or unit identity. Unknown-return source IDs and quantities are scoped to each allocation or movement; Supply verifies their ownership and cumulative consumption. The sale event explicitly distinguishes verified valuation from unresolved cost. No online deficit is represented as a sale: shortages are released through the reservation/packing workflow. The event uses version v6 and requires coordinated producer and consumer upgrades. The POS sale event and packing model are unchanged.

## v50.0.0 (2026-10-29)

The `inventory.pos_sale_committed` event is now v2. Each movement carries exactly one known-lot physical, unknown-identity physical, or deficit evidence variant and an explicit valued or unresolved cost status. Unknown physical movements retain return source IDs and quantities; a deficit carries a lot only when evidenced. Supply validates source evidence and cumulative quantities; consumers must reject inconsistent variants and cost statuses. The v1 `is_deficit` and top-level `lot_id` fields are removed. Producers and consumers must upgrade together to module path `/v50`. The packing model is unchanged.

## v49.1.0 (2026-10-29)

Add an unpriced POS cart package selection with immutable package identity and quantity. It is not a quote, stock claim or sale authorization; Orders must obtain Pricing and Supply evidence before finalizing the sale.

## v49.0.0 (2026-10-29)

Offline sale journal evidence identifies the cashier's authentication as either a device-bound offline PIN credential revision or an authenticated pre-outage password session. Services verify the relevant Identity evidence; the device's claim does not prove a sale time or authentication by itself. The previous standalone credential fields are removed. This breaking release uses module path `/v49` and requires coordinated consumer upgrades. The packing model is unchanged.

## v48.0.1 (2026-10-29)

Clarify that Orders' verified digital gift face-value instrument is not a Pricing quote or stock sale and its synthetic snapshot has no Supply sale-evidence variant. Pricing quote lines continue to require exactly one appropriate variant.

## v48.0.0 (2026-10-29)

Online price snapshots replace the former `eligibility` field with `sale_evidence`, whose stocked, wholesale-backorder and POS-merchandise variants carry distinct evidence. Order components distinguish a live Pricing quote snapshot from an offline POS price snapshot, which has a stable line identity, signed-book and journal references, price and tax bases, and no fabricated quote or tax-rule identity. Producers and consumers must require exactly one appropriate variant and verify its owner evidence; POS merchandise does not assert physical stock. Shared offline evidence records the journal, signed price-book provenance, cash tender, cached merchant identity and price-review findings. Custom-price evidence identifies the original and override quantity bases and the original tax-inclusion basis. This breaking change uses module path `/v48` and requires coordinated consumer upgrades.

## v47.3.0 (2026-10-29)

Packing discrepancies identify the affected order item. The `fulfilment.packing_updated` event uses version v6; Supply and Orders must upgrade together and validate item-level evidence.

## v47.2.0 (2026-10-29)

- Add an unreserved POS inventory movement event that distinguishes physical issues from deficit issues without reservation identities.

## v47.1.0 (2026-10-29)

Order status history includes the optional verified actor ID, allowing physical task authorization to use the same durable staff identity as the order audit.

## v47.0.0 (2026-10-29)

Breaking picking and packing cutover: retire picking lists and item-level picking progress. Orders record picking start and completion; packing records retain order generation, quantities, containers, discrepancies, actors and timestamps. Consumers must upgrade in coordination. The changed `fulfilment.packing_updated` payload uses event version v5; Supply and Orders must cut over together.

## v46.0.1 (2026-10-27)

Correct both `campaign.changed` test registry entries to v3, matching the existing payload and Customers publisher. This patch distributes metadata/test corrections only: no event version, payload shape, Go API, module major, or consumer dependency pin changes.

A separate patch release is required because the release guard treats tests and release documentation as immutable release contents. Keep the published v46.0.0 tag unchanged. Existing Customers deployments may continue using v46.0.0; their actual publisher already emits v3.

Verification: independent-module Go tests and release alignment.

## v46.0.0 (2026-10-24)

Campaign and coupon v2 direct cutover (change `campaign-coupon-v2`). The module is now `github.com/Potato-Mart/Backend-Shared-Contract/v46`.

Campaign records support incomplete actor-owned drafts, localized description, canonical owning market and currency, retail/wholesale audience sets, explicit schedule/timezone, multiple independently ordered placements, and typed promotion/coupon identity links. Publication and effective state, revisions and timestamps are server-owned. Singular placement, severity/message style, authored navigation/CTA, series selection and generic benefit references are retired. Campaign audience is independent from offer audience and checkout authentication.

Coupon definitions separate visibility, acquisition mode and automatic cohort policy; receiving eligibility, redemption eligibility, independent/inherited scope and windows; typed benefits, currency-aware minimum spend, entitlement issuance cap and redemption limits. Permanent customer/coupon entitlement identity is separate from usage/reservations. Customers owns authority and orchestration; Pricing owns issuance and redemption policy. HTTP DTOs and routes remain in their services.

`campaign.changed` payload v3 replaces campaign lifecycle fields. Its test-only version registry records v3; correcting the former v2 registry entry does not introduce a new payload version or change the wire shape. Unchanged `coupon.changed` v1 and `promotion.changed` v3 retain their versions. Event versions are independent from this module and HTTP v2.

Release this contract before updating backend module/CI pins. Customers, Pricing, Notification, Supply and Orders deploy as a coordinated replacement, followed by Admin Web and affected POS checkout contracts. New paths use separate storage and do not read or transform pre-cutover records. No migration, backfill, adapters, dual operation or rollback is included. Historical coupon handling, including pre-cutover refund restoration, is outside this release.

All retail/wholesale storefront repositories are excluded. Clients still using retired campaign/coupon APIs may lose those features until separately updated. Pause affected admission and workers, require drained old operations/holds/events, deploy production only, smoke test under held admission, and resume only on success. Failed checks remain paused for correction.

Verification: JSON serialization and enum coverage; campaign/coupon model boundaries; unrelated contract-preservation gates; full `GOWORK=off go test -count=1 ./...` and release alignment.

## v45.5.0 (2026-10-22)

Add the additive `revision` field to `product.Product`. Supply advances it on
every successful write to the stored product document and admin clients echo
it back as an `expected_revision` precondition; `0` only appears on documents
written before Supply backfills its own store. Add the additive leaf enum
`measurement_enums.NetContentUnit` (`g`, `kg`, `mL`, `L`, `m`, `ea`) that
publishes the closed net-content unit vocabulary Supply enforces; both measures
of one net content declaration must share a dimension (mass, volume, length
or count). `measurement.MeasurementUnit` remains an open string. Existing
models are otherwise unchanged; no consumer migration is required.

## v45.4.0 (2026-10-21)

Add the additive `pkg/contracts/supply/catalogue/selection` package for curated,
ordered product lists. `ProductSelection` carries an immutable `code`, a
public `slug` editable only while `draft`, a `kind` (`badge` or `section`), a
`status` (`draft`, `published` or `archived`), localized `name` and optional
`description`, code-only `icon` and `cover` media references, an admin-set
`display_order` and a `revision` advanced by every successful write.
`ProductSelectionItem` records membership as `selection_code`, `sku_code` and
a zero-based `position`. Membership references products by SKU code and is
independent of collections and category tags. Supply owns persistence,
validation and APIs. Existing models are unchanged; no migration is required.

## v45.3.0 (2026-10-20)

Add the additive `stock.restock_alert_triggered` v1 event on the existing
`stock-events` topic, carried by `StockRestockAlertTriggeredEvent`. Supply owns
restock subscriptions and produces one event per subscriber when a SKU returns
to stock in a market; `alert_id` is the aggregate and idempotency key and the
subscription clears when it fires. The payload carries `user_id`,
`retail_customer_number` and localized `product_name` entries so Notification
can consume it and send push/inbox copy without a lookup. Orders acknowledges
it as a peer event on its stock-events subscription. Existing event types and
payloads are unchanged; no migration is required.

## v45.2.0 (2026-10-14)

Add `held`, `released` and `dropped` point-award states and the optional
`CustomerPaymentSummary.points_held` integer. Held points are excluded from
spendable wallet balances; a present zero is distinct from unavailable evidence.
Existing states remain readable for stored history. Pricing owns preparation,
calculation and wallet release; Payments owns completion/refund reconciliation.
Their HTTP DTOs and persistence policy remain service-owned.

Publish before Pricing and Payments adopt the pin. Admin, Orders, storefront
and POS projections must preserve unknown states and must not treat `held` as
spendable or `pending` as a known zero. Existing JSON decoding retains unknown
string states; `IsValid` intentionally rejects unknown values. Owner follow-up
issues track coordinated consumers; this release does not prove adoption.
No migration, backfill or event payload change is included.

## v45.1.0 (2026-10-14)

Add `coupon_enums.DistributionReferralAssigned` with wire value
`REFERRAL_ASSIGNED` for coupons issued only through qualified referral awards.
`DistributionAssigned` retains its existing `ASSIGNED` wire value and cohort
distribution meaning. `SELF_CLAIM_BY_CODE` and `AUTO_MEMBER_CLAIM` remain
unchanged. This additive enum release retains the `/v45` module path and all
existing coupon fields.

Pricing owns referral-only issuance, distribution selection, eligibility and
assignment persistence. Customers owns referral qualification and configured
coupon selection. Their service behavior and HTTP DTOs remain outside this
model-only module. The new value must not fall back to cohort assignment,
self-claim or automatic member distribution.

Publish the immutable release before Pricing and Customers adopt its module
pin. Pricing API schemas and Admin, storefront and POS enum consumers must
handle the new value before operators configure referral coupons. Older enum
validators reject it; ordinary JSON decoding preserves unknown strings without
validating or normalizing them. Consumer adoption and deployment require their
own checks and are not established by this release. There is no migration,
data reset, default coupon or new event payload.

Contract tests lock each existing and new distribution wire value, distinct
coupon round trips, `IsValid`/`String` behavior and unknown-value preservation.

## v45.0.0 (2026-10-14)

Remove vouchers as a supported instrument. Coupons retain their existing
definitions, assignments and permanent entitlement identity; gift cards, points
and other reward families retain their models. This breaking release uses
`github.com/Potato-Mart/Backend-Shared-Contract/v45` with no aliases or conversion
adapters for the removed instrument.

Remove `special.Voucher`, `reservation.VoucherBenefitReservation`,
`wallet_enums.VoucherStatus`, and `order.VoucherRedemptionSnapshot`. Remove
`RewardTypeVoucher`, `WalletInstrumentTypeVoucher` and
`CustomerPaymentAllocationKindVoucher`; their former wire values are no longer
valid. Ordinary JSON decoding of string enums does not itself validate them.

Remove `RewardBenefit.voucher_code_prefix` and `voucher_value`,
`RewardRedemptionOutcome.voucher_code`, `RewardRedemptionSnapshot.voucher_code`,
`CheckoutBenefitReservation.voucher`, `CustomerWalletSummary.active_vouchers`
and `Order.voucher_redemption`. Rename referral-profile
`RewardVouchersIssued` / `reward_vouchers_issued` to
`RewardCouponsIssued` / `reward_coupons_issued`, and `RewardVoucherCodes` /
`reward_voucher_codes` to `RewardCouponCodes` / `reward_coupon_codes`.
The coupon receipt fields retain their integer count and string-list shapes.

Remove `Reward.TriggerTierKey` / `trigger_tier_key` and
`Reward.IssueOnTierAchievement` / `issue_on_tier_achievement`. Tier gifts use
automatic coupon distribution and receiving-tier eligibility; they no longer
use the retired reward-driven issuance configuration. `MinimumTierKey` remains
the eligibility requirement for a points-redeemable reward.

Pricing and Customers must adopt the released module and implement the matching
coupon-only service behavior and referral issuance interface. Orders, Payments,
Admin Web, storefront and POS consumers must remove the retired fields and
instrument selections before claiming compatibility with the new provider APIs.
Consumers pinned to an older immutable module remain on that contract until
they deliberately adopt the new major. Publication alone does not qualify
runtime rollout or consumer adoption.

This is a fresh-data contract cutover: no data migration, deletion, reset,
runtime configuration, HTTP DTO, service policy or event workflow is added.
Issuance eligibility, referral limits, coupon selection, idempotency and
assignment persistence remain with their authoritative services. Tests cover
coupon referral JSON, supported and retired enum values, absence of voucher
production models/fields, retired reward tier-issuance fields, and the deliberate
historical-manifest removals.

## v44.1.0 (2026-10-06)

Add `AuthMethodPIN` with wire value `pin` for reusable staff PIN authentication
through Identity's authorized POS flow. Existing authentication-method values,
`LoginSession` fields, identity providers and assurance levels are unchanged.
The value grants no MFA or assurance upgrade. No barcode authentication-method
value is introduced.

Add optional `UserProfile.employee_id` as a string, matching the existing
`AdminAccountProfile.employee_id`. It represents the same Identity-assigned
eight-digit workforce identifier, preserves leading zeros and is omitted for
customers and legacy records until assigned. Identity owns generation,
uniqueness, backfill, persistence and authorized projection. The identifier is
not a PIN or hash, and authorized profile exposure does not establish secrecy.

This additive model release retains the `/v44` module path. JSON fixtures cover
PIN and existing session methods, unknown strings, omitted legacy methods,
unchanged session evidence and employee-ID string/omission semantics. The
module remains dependency-free and JSON-model-only; BSON mapping and refresh
preservation tests belong to Identity. No routes, credentials, validators,
token claims, persistence rules or runtime authentication are added here.

Read-only source inventory on 2026-10-06 found Identity and Customers pinned to
`/v43 v43.0.0`; Orders, Payments and Pricing to `/v44 v44.0.0`; Supply to
`/v42 v42.0.0`; Insights to `/v39 v39.0.0`; and Notification to `/v40 v40.0.0`.
Current service CI declarations have no separate hardcoded contract-version
input. No unkeyed `UserProfile` construction was found in these services.

Before PIN emission, Identity must deliberately adopt the released module,
implement its service-owned credential/session behavior and employee-ID
projection, and retain the original sign-in method through refresh. Admin Web
must widen its closed authentication-method union, add the profile field and
localized PIN label, and provide an unknown-method display fallback. Its
generated browser snapshot must follow Identity's updated API schema. POS
currently strips unknown profile fields and must explicitly retain employee-ID
strings when adopting that projection. Customers' ordinary JSON decoding
tolerates additive fields, but intended employee-ID propagation needs explicit
mapping updates. Retail Web's closed session union needs review if workforce
sessions can reach it; retail iOS has an unknown-method fallback and Android
ignores unknown JSON fields. Wholesale Web has no affected projection, and
wholesale native repositories remain empty or planning-only.

Consumer repositories were inspected without edits or consumer gate execution.
These findings establish the scoped schema-publication order, not deployed
compatibility or PIN readiness. Consumer qualification and Identity admission
controls must precede new emission. Admin sign-in remains email and password;
PIN management and POS authentication are separate owning-service/client work.
Adopting `/v44` from an older major also requires the independent campaign and
other migration review already described in earlier releases.

## v44.0.0 (2026-10-06)

Replace campaign placement vocabulary with four canonical surfaces:
`announcement_bar` is the thin top header strip; `home_banner` is the web home
hero or mobile home banner above the collection rail; `account_banner` remains
the mobile Account banner below the order-status strip; and `home_modal` is the
initial home-page popup.

Remove the constants and validity support for `top_banner`, `home_hero`,
`modal`, `checkout_notice` and `product_notice`. There are no aliases, automatic
conversions, normalization helpers or default placement. Ordinary JSON decoding
preserves unrecognized strings, including retired values, but `IsValid` rejects
them. Decoding tolerance does not grant semantic or rendering support.

This breaking release uses
`github.com/Potato-Mart/Backend-Shared-Contract/v44`. Campaign fields and wire
names, CTA text/href/typed destinations, benefit references, localization, media,
targeting, scheduling, lifecycle and audit evidence retain their shapes. The
forecasting placement field remains a string-valued placement. The
`CampaignChangedEvent` payload, event type/topic and event version are unchanged;
the event contains no placement or authored-content field. Fixtures cover all
four surfaces, invalid legacy/future values and unchanged campaign/event evidence.

This is a Shared-Contract-only cutover. Customers and existing clients still use
legacy queries and authoring rules. Their adoption must update module and CI
pins, DTOs, generated OpenAPI, authoring, queries and rendering. Customers must
review migration of the three renamed surfaces and archive or otherwise review
checkout/product notices; this release performs no record migration. Pricing
retains eligibility and benefit authority. Publishing v44 establishes the schema
without activating runtime adoption or proving live rendering compatibility.

## v43.0.1 (2026-10-06)

Add shared-wire acceptance fixtures for existing gift-card, checkout benefit
reservation, order, payment, customer allocation, receipt and refund-event
records. Cover two-card mixed funding, gift-only and external-only funding,
partial mixed refunds, ordered wallet restoration and absent, known-zero and
positive refund amounts. Integer minor units, currencies, payment identities,
wallet references and original receipt funding rows survive JSON round trips.
Gift funding remains a tender rather than a promotion discount or a reduction
of the commercial order total.

Production models, enums, JSON names and the `/v43` module path are unchanged.
Orders, Pricing and Payments retain allocation and refund authority. These
fixtures establish shared-wire acceptance, not live integration evidence;
migrations, service DTOs and pins, OpenAPI and client adoption remain outside
this release. Existing money, currency-exponent, enum and gift-card
secret-exclusion coverage continues to run in the contract gate.

## v43.0.0 (2026-10-06)

Replace `MembershipTier.MarketCode` and `MembershipAccount.MarketCode` with
`MarketCodes []string`, serialized as `market_codes` without `omitempty`. The
legacy `market_code` field is removed from these two models; no compatibility
alias, automatic conversion or data migration is included. Nil lists serialize
as `null` and empty lists as `[]`; neither grants global availability. Unrelated
owning and transaction market fields remain singular.

Membership is selected-market scoped within one tier group per country and
currency. All tiers in the group share its selected markets. Existing
`country_code` and tier threshold currency describe the group; tier keys remain
globally unique and account IDs remain retail customer numbers. The market list
also describes staff geographic access, subject to Pricing-owned role
permissions. Other tier and account fields retain their existing shapes.

This is a breaking schema release under
`github.com/Potato-Mart/Backend-Shared-Contract/v43`. Consumers adopt the module
major and their CI contract-version pins deliberately. Pricing must implement
nonempty, unique market validation, country/currency and group consistency,
account participation, selected-market availability and staff scope enforcement.
It must also establish annual qualification calendar behavior because the
account no longer carries a singular market timezone anchor. Service DTOs, BSON
persistence, migrations, OpenAPI and client projections remain consumer-owned;
publishing this contract does not activate those runtime behaviors.

## v42.0.1 (2026-10-04)

Consolidate repository documentation into OpenAPI status and three development files. Update documentation-dependent tests and release tooling to the surviving paths. Shared production model files and their JSON shapes are unchanged from v42.0.0. The patch metadata preserves immutable release payload checks without rewriting the existing tag.

Historical source and complete release records remain available through published Git tags and GitHub releases.
