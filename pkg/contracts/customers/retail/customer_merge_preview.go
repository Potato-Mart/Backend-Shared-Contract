package retail

import "time"

// CustomerMergePreview is the staff-facing dry run of folding
// SourceCustomerNumber into TargetCustomerNumber. CanMerge is true only when
// Refusals is empty across Customers and every peer. Services holds each
// service's preview with its counts, and Refusals and Conflicts repeat every
// service's entries so a client can read them in one place.
type CustomerMergePreview struct {
	SourceCustomerNumber string                     `json:"source_customer_number"`
	TargetCustomerNumber string                     `json:"target_customer_number"`
	CanMerge             bool                       `json:"can_merge"`
	Refusals             []CustomerMergeRefusal     `json:"refusals,omitempty"`
	Services             []CustomerMergePeerPreview `json:"services,omitempty"`
	Conflicts            []CustomerMergeConflict    `json:"conflicts,omitempty"`
	PreviewedAt          time.Time                  `json:"previewed_at"`
}
