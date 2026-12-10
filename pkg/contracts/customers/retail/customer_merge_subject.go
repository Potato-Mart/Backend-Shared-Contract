package retail

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"

// CustomerMergeSubject identifies the merge a peer previews or applies: the
// source customer folded into the target, under MergeOperationID, which is
// the peer's idempotency key. TargetAccountID and TargetUserID are the
// target's Identity sign-in, absent when the target has none; only the target
// may hold one. Actor is the staff member who asked for the merge. Each peer
// embeds this record in its own internal preview and apply calls.
type CustomerMergeSubject struct {
	MergeOperationID     string            `json:"merge_operation_id,omitempty"`
	SourceCustomerNumber string            `json:"source_customer_number"`
	TargetCustomerNumber string            `json:"target_customer_number"`
	TargetAccountID      string            `json:"target_account_id,omitempty"`
	TargetUserID         string            `json:"target_user_id,omitempty"`
	Actor                security.ActorRef `json:"actor"`
}
