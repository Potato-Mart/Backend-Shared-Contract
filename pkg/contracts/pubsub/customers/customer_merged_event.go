package customers

import "time"

// CustomerMergedEvent is emitted on the customer-events topic
// (customer.merged) when Customers completes a CustomerMergeOperation that
// folded SourceCustomerNumber into TargetCustomerNumber. AggregateID is the
// source customer number. The merge is irreversible: consumers repoint any
// projection keyed by the source customer number to the target and treat a
// redelivery of the same MergeOperationID as already applied. It carries no
// contact details.
type CustomerMergedEvent struct {
	MergeOperationID     string    `json:"merge_operation_id"`
	SourceCustomerNumber string    `json:"source_customer_number"`
	TargetCustomerNumber string    `json:"target_customer_number"`
	OccurredAt           time.Time `json:"occurred_at"`
}
