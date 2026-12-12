package retail

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"

// CustomerMergeSubject identifies the merge a peer previews or applies: the
// source customer folded into the target, under MergeOperationID, which is
// the peer's idempotency key. TargetAccountID and TargetUserID are the
// target's Identity sign-in, absent when the target has none.
// SourceAccountID and SourceUserID are the source's Identity sign-in, absent
// when the source has none; a staff merge that also moves logins sends them
// so each peer can re-key what it holds under the source's account or user
// onto the target's. A peer that predates them merges by customer number
// only. Actor is the staff member who asked for the merge. Each peer embeds
// this record in its own internal preview and apply calls.
type CustomerMergeSubject struct {
	MergeOperationID     string            `json:"merge_operation_id,omitempty"`
	SourceCustomerNumber string            `json:"source_customer_number"`
	TargetCustomerNumber string            `json:"target_customer_number"`
	TargetAccountID      string            `json:"target_account_id,omitempty"`
	TargetUserID         string            `json:"target_user_id,omitempty"`
	SourceAccountID      string            `json:"source_account_id,omitempty"`
	SourceUserID         string            `json:"source_user_id,omitempty"`
	Actor                security.ActorRef `json:"actor"`
}
