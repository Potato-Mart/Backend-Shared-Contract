package enums_test

import (
	"testing"

	preference_enums "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/preference/preference_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/analytics/analytics_enums"
)

func TestCustomerEnumsValidateKnownValues(t *testing.T) {
	assertStringEnums(t, []enumCase{
		{name: "analytics.ChurnRisk", valid: []stringEnum{analytics_enums.ChurnRiskLow, analytics_enums.ChurnRiskMedium, analytics_enums.ChurnRiskHigh}, invalid: analytics_enums.ChurnRisk("__invalid__")},
		{name: "customerenum.CustomerAcquisitionSource", valid: []stringEnum{retail_enums.CustomerAcquisitionSourceOnline, retail_enums.CustomerAcquisitionSourcePOS, retail_enums.CustomerAcquisitionSourceImport, retail_enums.CustomerAcquisitionSourceManual, retail_enums.CustomerAcquisitionSourcePhone}, invalid: retail_enums.CustomerAcquisitionSource("__invalid__")},
		{name: "customerenum.CustomerGender", valid: []stringEnum{retail_enums.CustomerGenderFemale, retail_enums.CustomerGenderMale, retail_enums.CustomerGenderNonBinary}, invalid: retail_enums.CustomerGender("__invalid__")},
		{name: "customerenum.CustomerIdentityKind", valid: []stringEnum{retail_enums.CustomerIdentityKindPhone, retail_enums.CustomerIdentityKindEmail, retail_enums.CustomerIdentityKindLine, retail_enums.CustomerIdentityKindMemberCard, retail_enums.CustomerIdentityKindPOSID, retail_enums.CustomerIdentityKindExternal}, invalid: retail_enums.CustomerIdentityKind("__invalid__")},
		{name: "customerenum.CustomerStatus", valid: []stringEnum{retail_enums.CustomerStatusActive, retail_enums.CustomerStatusInactive, retail_enums.CustomerStatusBlocked, retail_enums.CustomerStatusClosed}, invalid: retail_enums.CustomerStatus("__invalid__")},
		{name: "customerenum.CustomerMergeStatus", valid: []stringEnum{retail_enums.CustomerMergeStatusPending, retail_enums.CustomerMergeStatusFenced, retail_enums.CustomerMergeStatusApplying, retail_enums.CustomerMergeStatusCompleted, retail_enums.CustomerMergeStatusFailed}, invalid: retail_enums.CustomerMergeStatus("__invalid__")},
		{name: "customerenum.CustomerMergePeerStatus", valid: []stringEnum{retail_enums.CustomerMergePeerStatusPending, retail_enums.CustomerMergePeerStatusApplied, retail_enums.CustomerMergePeerStatusFailed}, invalid: retail_enums.CustomerMergePeerStatus("__invalid__")},
		{name: "customerenum.CustomerMergeService", valid: []stringEnum{retail_enums.CustomerMergeServiceCustomers, retail_enums.CustomerMergeServiceOrders, retail_enums.CustomerMergeServicePricing, retail_enums.CustomerMergeServicePayments, retail_enums.CustomerMergeServiceIdentity, retail_enums.CustomerMergeServiceSupply, retail_enums.CustomerMergeServiceNotification}, invalid: retail_enums.CustomerMergeService("__invalid__")},
		{name: "customerenum.CustomerMergeRefusalReason", valid: []stringEnum{retail_enums.CustomerMergeRefusalReasonSameCustomer, retail_enums.CustomerMergeRefusalReasonCustomerNotFound, retail_enums.CustomerMergeRefusalReasonCustomerClosed, retail_enums.CustomerMergeRefusalReasonWholesaleCustomer, retail_enums.CustomerMergeRefusalReasonBothHaveSignIn, retail_enums.CustomerMergeRefusalReasonSourceHasSignIn, retail_enums.CustomerMergeRefusalReasonLegalHold, retail_enums.CustomerMergeRefusalReasonRetentionPeriod, retail_enums.CustomerMergeRefusalReasonClosureInProgress, retail_enums.CustomerMergeRefusalReasonMergeInProgress, retail_enums.CustomerMergeRefusalReasonSourceOpenOrders, retail_enums.CustomerMergeRefusalReasonSourceActiveCarts, retail_enums.CustomerMergeRefusalReasonSourceActiveSubscription, retail_enums.CustomerMergeRefusalReasonSourceOpenGroupOrder, retail_enums.CustomerMergeRefusalReasonSourceSavedPaymentMethod, retail_enums.CustomerMergeRefusalReasonSourcePointsInFlight, retail_enums.CustomerMergeRefusalReasonSourceActivePointReservations, retail_enums.CustomerMergeRefusalReasonSourcePendingRewardRedemption, retail_enums.CustomerMergeRefusalReasonSourceActiveBenefitReservation, retail_enums.CustomerMergeRefusalReasonPeerUnavailable}, invalid: retail_enums.CustomerMergeRefusalReason("__invalid__")},
		{name: "customerenum.BuyerType", valid: []stringEnum{retail_enums.BuyerTypeGuestRetail, retail_enums.BuyerTypeRetailCustomer, retail_enums.BuyerTypeWholesaleOrganisation}, invalid: retail_enums.BuyerType("__invalid__")},
		{name: "customerenum.ReceiptFormat", valid: []stringEnum{preference_enums.ReceiptFormatElectronic, preference_enums.ReceiptFormatPaper}, invalid: preference_enums.ReceiptFormat("__invalid__")},
		{name: "customerenum.PreferredContactMethod", valid: []stringEnum{preference_enums.PreferredContactMethodEmail, preference_enums.PreferredContactMethodPhone}, invalid: preference_enums.PreferredContactMethod("__invalid__")},
	})
}

func TestCustomerMergeEnumWireValues(t *testing.T) {
	for _, tc := range []struct {
		got  string
		want string
	}{
		{retail_enums.CustomerMergeStatusPending.String(), "pending"},
		{retail_enums.CustomerMergeStatusFenced.String(), "fenced"},
		{retail_enums.CustomerMergeStatusApplying.String(), "applying"},
		{retail_enums.CustomerMergeStatusCompleted.String(), "completed"},
		{retail_enums.CustomerMergeStatusFailed.String(), "failed"},
		{retail_enums.CustomerMergePeerStatusApplied.String(), "applied"},
		{retail_enums.CustomerMergeServicePayments.String(), "payments"},
		{retail_enums.CustomerMergeServiceIdentity.String(), "identity"},
		{retail_enums.CustomerMergeServiceSupply.String(), "supply"},
		{retail_enums.CustomerMergeServiceNotification.String(), "notification"},
		{retail_enums.CustomerMergeRefusalReasonSourceHasSignIn.String(), "source_has_sign_in"},
		{retail_enums.CustomerMergeRefusalReasonBothHaveSignIn.String(), "both_have_sign_in"},
		{retail_enums.CustomerMergeRefusalReasonSourceActiveBenefitReservation.String(), "source_active_benefit_reservation"},
		{retail_enums.CustomerMergeRefusalReasonPeerUnavailable.String(), "peer_unavailable"},
	} {
		if tc.got != tc.want {
			t.Fatalf("customer merge enum wire value = %q, want %q", tc.got, tc.want)
		}
	}
}
