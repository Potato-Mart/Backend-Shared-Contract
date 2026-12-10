package retail_enums

// CustomerMergeService names a service that previews or applies its part of
// a retail customer merge. Customers orchestrates; Orders, Pricing and
// Payments are the peers.
type CustomerMergeService string

const (
	CustomerMergeServiceCustomers CustomerMergeService = "customers"
	CustomerMergeServiceOrders    CustomerMergeService = "orders"
	CustomerMergeServicePricing   CustomerMergeService = "pricing"
	CustomerMergeServicePayments  CustomerMergeService = "payments"
)

// IsValid reports whether s is a known CustomerMergeService value.
func (s CustomerMergeService) IsValid() bool {
	switch s {
	case CustomerMergeServiceCustomers, CustomerMergeServiceOrders,
		CustomerMergeServicePricing, CustomerMergeServicePayments:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s CustomerMergeService) String() string { return string(s) }
