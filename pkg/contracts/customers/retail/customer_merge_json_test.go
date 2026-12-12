package retail_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security/security_enums"
	customers "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"
)

func assertCustomerMergeRoundTrip[T any](t *testing.T, value T, wantKeys ...string) {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatalf("unmarshal %T object: %v", value, err)
	}
	if len(object) != len(wantKeys) {
		t.Fatalf("%T JSON has %d keys, want %v: %s", value, len(object), wantKeys, payload)
	}
	for _, key := range wantKeys {
		if _, ok := object[key]; !ok {
			t.Fatalf("%T JSON missing %q: %s", value, key, payload)
		}
	}
	var decoded T
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal %T: %v", value, err)
	}
	if !reflect.DeepEqual(decoded, value) {
		t.Fatalf("%T did not round-trip:\n got %+v\nwant %+v", value, decoded, value)
	}
}

func TestRetailCustomerStaffVerificationJSONShape(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	assertCustomerMergeRoundTrip(t, customers.RetailCustomerContactVerification{
		Value: "+61400000000", VerifiedAt: &at, VerifiedBy: "staff-1",
		VerifiedByEmail: "staff@example.test", Reason: "called the customer", RequestID: "req-1",
	}, "value", "verified_at", "verified_by", "verified_by_email", "reason", "request_id")
	assertCustomerMergeRoundTrip(t, customers.RetailCustomerContactVerification{})

	assertCustomerMergeRoundTrip(t, customers.RetailCustomerStaffVerification{
		Email: &customers.RetailCustomerContactVerification{Value: "a@example.test", VerifiedAt: &at, VerifiedBy: "staff-1"},
	}, "email")
	assertCustomerMergeRoundTrip(t, customers.RetailCustomerStaffVerification{})

	// A customer without staff verification or a merge keeps its old shape.
	payload, err := json.Marshal(customers.RetailCustomer{ID: "retail_1"})
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatal(err)
	}
	if _, ok := object["staff_verification"]; ok {
		t.Fatalf("empty staff_verification must be omitted: %s", payload)
	}
	assertCustomerMergeRoundTrip(t, customers.RetailCustomerLifecycle{Status: retail_enums.CustomerStatusActive}, "status")
}

func TestRetailCustomerLifecycleMergedIntoJSONShape(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	assertCustomerMergeRoundTrip(t, customers.RetailCustomerLifecycle{
		Status: retail_enums.CustomerStatusClosed, ClosedAt: &at, ClosedReason: "merged",
		MergedInto: "RC-2", MergedAt: &at,
	}, "status", "closed_at", "closed_reason", "merged_into", "merged_at")
}

func TestCustomerMergeOperationJSONShape(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	actor := security.ActorRef{ActorID: "staff-1", ActorEmail: "staff@example.test", ActorDomain: security_enums.IdentityDomainWorkforce}
	receipt := customers.CustomerMergePeerReceipt{
		Service: retail_enums.CustomerMergeServiceOrders, MergeOperationID: "merge-1",
		Status: retail_enums.CustomerMergePeerStatusApplied, AppliedAt: &at, Counts: map[string]int64{"orders": 3},
	}
	assertCustomerMergeRoundTrip(t, receipt, "service", "merge_operation_id", "status", "applied_at", "counts")
	assertCustomerMergeRoundTrip(t, customers.CustomerMergePeerReceipt{
		Service: retail_enums.CustomerMergeServicePayments, Status: retail_enums.CustomerMergePeerStatusFailed, ErrorReason: "peer_unavailable",
	}, "service", "status", "error_reason")

	assertCustomerMergeRoundTrip(t, customers.CustomerMergeOperation{
		ID: "merge-1", SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2",
		TargetAccountID: "acct-2", TargetUserID: "user-2",
		Status: retail_enums.CustomerMergeStatusCompleted, Receipts: []customers.CustomerMergePeerReceipt{receipt},
		Actor: actor, Reason: "same person", RequestID: "req-1",
		CreatedAt: at, UpdatedAt: at, CompletedAt: &at,
	}, "id", "source_customer_number", "target_customer_number", "target_account_id", "target_user_id",
		"status", "receipts", "actor", "reason", "request_id", "created_at", "updated_at", "completed_at")
	assertCustomerMergeRoundTrip(t, customers.CustomerMergeOperation{
		ID: "merge-2", SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2",
		Status: retail_enums.CustomerMergeStatusFailed, Actor: actor, FailureReason: "peer_unavailable",
		CreatedAt: at, UpdatedAt: at,
	}, "id", "source_customer_number", "target_customer_number", "status", "actor", "failure_reason", "created_at", "updated_at")

	assertCustomerMergeRoundTrip(t, customers.CustomerMergeSubject{
		MergeOperationID: "merge-1", SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2",
		TargetAccountID: "acct-2", TargetUserID: "user-2", Actor: actor,
	}, "merge_operation_id", "source_customer_number", "target_customer_number", "target_account_id", "target_user_id", "actor")
	assertCustomerMergeRoundTrip(t, customers.CustomerMergeSubject{
		MergeOperationID: "merge-3", SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2",
		TargetAccountID: "acct-2", TargetUserID: "user-2", SourceAccountID: "acct-1", SourceUserID: "user-1", Actor: actor,
	}, "merge_operation_id", "source_customer_number", "target_customer_number", "target_account_id", "target_user_id",
		"source_account_id", "source_user_id", "actor")
	assertCustomerMergeRoundTrip(t, customers.CustomerMergeSubject{
		SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2", Actor: actor,
	}, "source_customer_number", "target_customer_number", "actor")
}

func TestCustomerMergePreviewJSONShape(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	refusal := customers.CustomerMergeRefusal{
		Service: retail_enums.CustomerMergeServiceOrders, Reason: retail_enums.CustomerMergeRefusalReasonSourceOpenOrders, Detail: "2 open orders",
	}
	conflict := customers.CustomerMergeConflict{Service: retail_enums.CustomerMergeServiceCustomers, Code: "date_of_birth_differs"}
	assertCustomerMergeRoundTrip(t, refusal, "service", "reason", "detail")
	assertCustomerMergeRoundTrip(t, conflict, "service", "code")

	peer := customers.CustomerMergePeerPreview{
		Service: retail_enums.CustomerMergeServiceOrders, Refusals: []customers.CustomerMergeRefusal{refusal},
		Counts: map[string]int64{"orders": 5}, Conflicts: []customers.CustomerMergeConflict{conflict},
	}
	assertCustomerMergeRoundTrip(t, peer, "service", "refusals", "counts", "conflicts")
	assertCustomerMergeRoundTrip(t, customers.CustomerMergePeerPreview{Service: retail_enums.CustomerMergeServicePricing}, "service")

	assertCustomerMergeRoundTrip(t, customers.CustomerMergePreview{
		SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2",
		Refusals: []customers.CustomerMergeRefusal{refusal}, Services: []customers.CustomerMergePeerPreview{peer},
		Conflicts: []customers.CustomerMergeConflict{conflict}, PreviewedAt: at,
	}, "source_customer_number", "target_customer_number", "can_merge", "refusals", "services", "conflicts", "previewed_at")
	// can_merge stays on the wire as an explicit false or true.
	assertCustomerMergeRoundTrip(t, customers.CustomerMergePreview{
		SourceCustomerNumber: "RC-1", TargetCustomerNumber: "RC-2", CanMerge: true, PreviewedAt: at,
	}, "source_customer_number", "target_customer_number", "can_merge", "previewed_at")
}
