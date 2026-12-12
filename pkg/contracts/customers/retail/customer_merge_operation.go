package retail

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"
)

// CustomerMergeOperation is Customers' record of folding a source retail
// customer into a target. It is irreversible once Status is completed.
//
// Customers fences the source, then calls Orders, Pricing and Payments in that
// order, each idempotent per ID, and keeps one receipt per service in
// Receipts. On completion the source is CLOSED with ClosedReason "merged" and
// RetailCustomerLifecycle.MergedInto set to TargetCustomerNumber, and
// Customers publishes customer.merged. TargetAccountID and TargetUserID are
// the target's Identity sign-in, absent when it has none; SourceAccountID and
// SourceUserID are the source's, absent when it has none. Reason is the staff
// note (at most 500 characters); RequestID correlates the staff request.
type CustomerMergeOperation struct {
	ID                   string                           `json:"id"`
	SourceCustomerNumber string                           `json:"source_customer_number"`
	TargetCustomerNumber string                           `json:"target_customer_number"`
	TargetAccountID      string                           `json:"target_account_id,omitempty"`
	TargetUserID         string                           `json:"target_user_id,omitempty"`
	SourceAccountID      string                           `json:"source_account_id,omitempty"`
	SourceUserID         string                           `json:"source_user_id,omitempty"`
	Status               retail_enums.CustomerMergeStatus `json:"status"`
	Receipts             []CustomerMergePeerReceipt       `json:"receipts,omitempty"`
	Actor                security.ActorRef                `json:"actor"`
	Reason               string                           `json:"reason,omitempty"`
	RequestID            string                           `json:"request_id,omitempty"`
	FailureReason        string                           `json:"failure_reason,omitempty"`
	CreatedAt            time.Time                        `json:"created_at"`
	UpdatedAt            time.Time                        `json:"updated_at"`
	CompletedAt          *time.Time                       `json:"completed_at,omitempty"`
}
