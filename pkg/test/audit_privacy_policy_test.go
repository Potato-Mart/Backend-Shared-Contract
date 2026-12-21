package pkg_test

import (
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/group"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/wholesale"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/identity/access"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/identity/account"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/identity/authorisation"
	notificationmessage "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/preference"
	notificationtemplate "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/merchant"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/receipt"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/register"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/settlement"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/coupon"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/membership"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/pricebook"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/tax"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/balance"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/giftcard"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/ledger"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/reservation"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/reward"
	notificationevent "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/notification"
	pricingevent "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/pricing"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/review"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/wish"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/courier"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/forecasting"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/fulfilment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/inventory"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/procurement"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse"
)

type typePolicy struct {
	model            reflect.Type
	requireAudit     bool
	requireProtected bool
}

// v34TypePolicyRegistry is the reviewed policy for mutable persisted roots,
// PII-bearing records, immutable ledgers, snapshots, projections, and events.
// It is intentionally explicit: a new root must be reviewed instead of
// inheriting audit or privacy metadata by package convention.
var v34TypePolicyRegistry = map[string]typePolicy{
	"gift card issued event v2":             {reflect.TypeOf(pricingevent.GiftCardIssuedEventV2{}), false, false},
	"capture confirmation evidence":         {reflect.TypeOf(payment.CaptureConfirmationEvidence{}), false, false},
	"capture timing evidence":               {reflect.TypeOf(payment.CaptureTimingEvidence{}), false, false},
	"gift card delivered event":             {reflect.TypeOf(notificationevent.GiftCardDeliveredEvent{}), false, false},
	"coupon receiving tier policy":          {reflect.TypeOf(coupon.ReceivingTierPolicy{}), false, false},
	"coupon tier restriction":               {reflect.TypeOf(coupon.TierRestriction{}), false, false},
	"coupon profile completion restriction": {reflect.TypeOf(coupon.ProfileCompletionRestriction{}), false, false},
	"tier refund proof":                     {reflect.TypeOf(membership.TierRefundProof{}), false, false},
	"membership tier metadata":              {reflect.TypeOf(membership.MembershipTierMetadataEntry{}), false, false},
	"delivery selection":                    {reflect.TypeOf(shipping.DeliverySelection{}), false, false},
	"tax category":                          {reflect.TypeOf(tax.TaxCategory{}), true, false},
	"tax rule":                              {reflect.TypeOf(tax.TaxRule{}), true, false},
	"delivery configuration":                {reflect.TypeOf(courier.DeliveryCompanyConfigurationEntry{}), false, false},
	"delivery company":                      {reflect.TypeOf(courier.DeliveryCompany{}), true, false},
	"delivery company reference":            {reflect.TypeOf(courier.DeliveryCompanyRef{}), false, false},
	// The credential value is transient; Supply protects its stored bundle.
	"delivery company custom metadata":      {reflect.TypeOf(courier.DeliveryCompanyCustomMetadataEntry{}), false, false},
	"delivery capabilities":                 {reflect.TypeOf(courier.DeliveryCapabilities{}), false, false},
	"delivery service area":                 {reflect.TypeOf(courier.DeliveryServiceArea{}), false, false},
	"shipping zone reference":               {reflect.TypeOf(courier.ShippingZoneRef{}), false, false},
	"carrier booking attempt":               {reflect.TypeOf(courier.CarrierBookingAttempt{}), true, true},
	"carrier booking summary":               {reflect.TypeOf(courier.CarrierBookingSummary{}), false, false},
	"carrier booking edits":                 {reflect.TypeOf(courier.CarrierBookingEdits{}), false, false},
	"carrier booking time window":           {reflect.TypeOf(courier.CarrierBookingTimeWindow{}), false, false},
	"carrier booking request summary entry": {reflect.TypeOf(courier.CarrierBookingRequestSummaryEntry{}), false, false},
	"customer message":                      {reflect.TypeOf(notificationmessage.CustomerMessage{}), true, false},
	"email design":                          {reflect.TypeOf(notificationmessage.EmailDesign{}), true, false},
	"wording version":                       {reflect.TypeOf(notificationmessage.WordingVersion{}), true, false},
	"notification template":                 {reflect.TypeOf(notificationtemplate.NotificationTemplate{}), true, false},
	"notification template binding":         {reflect.TypeOf(notificationtemplate.NotificationTemplateBinding{}), true, false},
	"notification template version":         {reflect.TypeOf(notificationtemplate.NotificationTemplateVersion{}), false, false},
	"translation review":                    {reflect.TypeOf(notificationtemplate.TranslationReview{}), false, false},
	"notification preference":               {reflect.TypeOf(preference.NotificationPreferences{}), true, true},
	"payment":                               {reflect.TypeOf(payment.Payment{}), true, true},
	"outbound shipment":                     {reflect.TypeOf(fulfilment.OutboundShipment{}), true, true},
	"merchant legal profile":                {reflect.TypeOf(merchant.MerchantLegalProfile{}), true, true},
	"settlement":                            {reflect.TypeOf(settlement.Settlement{}), true, true},
	"brand":                                 {reflect.TypeOf(classification.Brand{}), true, false},
	"stock location":                        {reflect.TypeOf(warehouse.StockLocation{}), true, false},
	"wish proposal":                         {reflect.TypeOf(wish.WishProposal{}), true, false},
	"wish candidate":                        {reflect.TypeOf(wish.WishCandidate{}), true, false},
	"wish ballot":                           {reflect.TypeOf(wish.WishBallot{}), true, false},
	"checkout reservation":                  {reflect.TypeOf(reservation.CheckoutBenefitReservation{}), true, true},
	"point reservation":                     {reflect.TypeOf(reservation.PointReservation{}), true, true},
	"coupon assignment":                     {reflect.TypeOf(coupon.CouponAssignment{}), true, true},
	"reward redemption":                     {reflect.TypeOf(reward.RewardRedemption{}), true, true},
	"shipping zone":                         {reflect.TypeOf(shipping.Zone{}), true, false},
	"shipping rate":                         {reflect.TypeOf(shipping.Rate{}), true, false},
	"arrival blacklist":                     {reflect.TypeOf(shipping.ShippingArrivalBlacklist{}), true, false},
	"SKU demand forecast":                   {reflect.TypeOf(forecasting.SKUDemandForecast{}), true, false},
	"retail customer":                       {reflect.TypeOf(retail.RetailCustomer{}), true, true},
	"group manager application":             {reflect.TypeOf(group.GroupOrderManagerApplication{}), true, true},
	"wholesale organisation":                {reflect.TypeOf(wholesale.WholesaleOrganisation{}), true, true},
	"wholesale application":                 {reflect.TypeOf(wholesale.WholesaleApplication{}), true, true},
	"organisation access":                   {reflect.TypeOf(wholesale.OrganisationAccess{}), true, true},
	"user account":                          {reflect.TypeOf(account.UserAccount{}), true, true},
	"retail account profile":                {reflect.TypeOf(account.RetailCustomerAccountProfile{}), true, true},
	"wholesale account profile":             {reflect.TypeOf(account.WholesaleCustomerAccountProfile{}), true, true},
	"user profile":                          {reflect.TypeOf(account.UserProfile{}), true, true},
	"auth identity":                         {reflect.TypeOf(account.AuthIdentity{}), true, true},
	"portal access":                         {reflect.TypeOf(access.PortalAccess{}), true, true},
	"role assignment":                       {reflect.TypeOf(authorisation.RoleAssignment{}), true, true},
	"membership account":                    {reflect.TypeOf(membership.MembershipAccount{}), true, true},
	"package price entry":                   {reflect.TypeOf(pricebook.PackagePriceEntry{}), true, false},
	"membership tier price-book assignment": {reflect.TypeOf(pricebook.MembershipTierPriceBookAssignment{}), true, false},
	"customer wallet":                       {reflect.TypeOf(balance.CustomerWallet{}), false, true},
	"login session":                         {reflect.TypeOf(access.LoginSession{}), false, true},
	"user device":                           {reflect.TypeOf(account.UserDevice{}), false, true},
	"qualifying spend ledger":               {reflect.TypeOf(membership.QualifyingSpendLedgerEntry{}), false, true},
	"point ledger":                          {reflect.TypeOf(ledger.PointLedgerEntry{}), false, true},
	"gift card transaction":                 {reflect.TypeOf(giftcard.GiftCardTransaction{}), false, true},
	"carrying cost movement":                {reflect.TypeOf(procurement.CarryingCostMovement{}), false, true},
	"stock movement":                        {reflect.TypeOf(inventory.StockMovement{}), false, true},
	"cash movement":                         {reflect.TypeOf(register.CashMovement{}), false, true},
	"receipt snapshot":                      {reflect.TypeOf(receipt.ReceiptSnapshot{}), false, true},
	"register session":                      {reflect.TypeOf(register.RegisterSession{}), true, true},
	"published review":                      {reflect.TypeOf(review.PublishedReview{}), false, false},
	"preference event":                      {reflect.TypeOf(notificationevent.NotificationPreferencesChangedEvent{}), false, false},
}

func TestAuditAndPrivacyTypePolicy(t *testing.T) {
	for name, policy := range v34TypePolicyRegistry {
		hasAudit := hasDirectEmbeddedField(policy.model, reflect.TypeOf(audit.AuditFields{}))
		if hasAudit != policy.requireAudit {
			t.Errorf("%s AuditFields = %v, want %v", name, hasAudit, policy.requireAudit)
		}
		hasProtection := hasDirectEmbeddedField(policy.model, reflect.TypeOf(security.DataProtectionFields{}))
		if hasProtection != policy.requireProtected {
			t.Errorf("%s DataProtectionFields = %v, want %v", name, hasProtection, policy.requireProtected)
		}
	}
}

func TestLifecycleAndConsentEvidencePolicy(t *testing.T) {
	lifecycle := reflect.TypeOf(audit.LifecycleAction{})
	for _, fieldName := range []string{"By", "At"} {
		field, ok := lifecycle.FieldByName(fieldName)
		if !ok || field.Tag.Get("json") == "" || strings.Contains(field.Tag.Get("json"), "omitempty") {
			t.Errorf("LifecycleAction.%s must be required", fieldName)
		}
	}
	if field, _ := lifecycle.FieldByName("At"); field.Type != reflect.TypeOf(time.Time{}) {
		t.Errorf("LifecycleAction.At = %s, want time.Time", field.Type)
	}

	consent := reflect.TypeOf(preference.NotificationChannelConsent{})
	for _, fieldName := range []string{"Actor", "Source", "PolicyVersion", "RequestID", "ChangedAt"} {
		field, ok := consent.FieldByName(fieldName)
		if !ok || field.Tag.Get("json") == "" || strings.Contains(field.Tag.Get("json"), "omitempty") {
			t.Errorf("NotificationChannelConsent.%s must be required", fieldName)
		}
	}
	if field, _ := consent.FieldByName("Actor"); field.Type != reflect.TypeOf(security.ActorRef{}) {
		t.Errorf("NotificationChannelConsent.Actor = %s, want security.ActorRef", field.Type)
	}

	event := reflect.TypeOf(notificationevent.NotificationPreferencesChangedEvent{})
	var fields []string
	for index := 0; index < event.NumField(); index++ {
		fields = append(fields, event.Field(index).Name)
	}
	sort.Strings(fields)
	want := []string{"AccountID", "ChangedChannels", "ChangedTopicCodes", "CustomerNumber", "PreferencesRevision", "UserID"}
	if !reflect.DeepEqual(fields, want) {
		t.Errorf("NotificationPreferencesChangedEvent fields = %v, want %v", fields, want)
	}
}

func TestCarryingCostMovementHasImmutableEvidence(t *testing.T) {
	model := reflect.TypeOf(procurement.CarryingCostMovement{})
	for _, fieldName := range []string{"Actor", "RequestID", "CorrelationID"} {
		if _, ok := model.FieldByName(fieldName); !ok {
			t.Errorf("CarryingCostMovement missing %s evidence", fieldName)
		}
	}
	if hasDirectEmbeddedField(model, reflect.TypeOf(audit.AuditFields{})) {
		t.Error("CarryingCostMovement must remain an immutable ledger without AuditFields")
	}
}

func hasDirectEmbeddedField(model, target reflect.Type) bool {
	for index := 0; index < model.NumField(); index++ {
		field := model.Field(index)
		if field.Anonymous && field.Type == target {
			return true
		}
	}
	return false
}
