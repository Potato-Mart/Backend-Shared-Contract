package retail

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"
)

// CustomerMergePeerReceipt is one service's outcome for a customer merge
// operation. A peer applies a merge once per MergeOperationID: a repeated
// apply returns the stored receipt instead of moving anything again. Counts
// holds what was moved under the same open keys as CustomerMergePeerPreview.
// ErrorReason is a stable snake_case code set only when Status is failed.
type CustomerMergePeerReceipt struct {
	Service          retail_enums.CustomerMergeService    `json:"service"`
	MergeOperationID string                               `json:"merge_operation_id,omitempty"`
	Status           retail_enums.CustomerMergePeerStatus `json:"status"`
	AppliedAt        *time.Time                           `json:"applied_at,omitempty"`
	Counts           map[string]int64                     `json:"counts,omitempty"`
	ErrorReason      string                               `json:"error_reason,omitempty"`
}
