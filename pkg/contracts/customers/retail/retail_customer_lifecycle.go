package retail

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/retail/retail_enums"
)

// RetailCustomerLifecycle groups the retail customer profile lifecycle.
//
// MergedInto and MergedAt are set on a source customer that a completed
// CustomerMergeOperation folded into another customer: MergedInto is the
// target customer number. Such a customer is CLOSED with ClosedReason
// "merged", and a merge is never undone.
type RetailCustomerLifecycle struct {
	Status        retail_enums.CustomerStatus `json:"status"`
	RegisteredAt  *time.Time                  `json:"registered_at,omitempty"`
	ActivatedAt   *time.Time                  `json:"activated_at,omitempty"`
	BlockedAt     *time.Time                  `json:"blocked_at,omitempty"`
	BlockedReason string                      `json:"blocked_reason,omitempty"`
	ClosedAt      *time.Time                  `json:"closed_at,omitempty"`
	ClosedReason  string                      `json:"closed_reason,omitempty"`
	MergedInto    string                      `json:"merged_into,omitempty"`
	MergedAt      *time.Time                  `json:"merged_at,omitempty"`
}
