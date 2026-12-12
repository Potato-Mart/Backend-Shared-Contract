package retail_enums

// CustomerMergeService names a service that previews or applies its part of
// a retail customer merge. Customers orchestrates; Orders, Pricing,
// Payments, Identity, Supply and Notification are the peers.
type CustomerMergeService string

const (
	CustomerMergeServiceCustomers CustomerMergeService = "customers"
	CustomerMergeServiceOrders    CustomerMergeService = "orders"
	CustomerMergeServicePricing   CustomerMergeService = "pricing"
	CustomerMergeServicePayments  CustomerMergeService = "payments"
	// Identity moves the source's sign-in bindings and ends its sessions.
	CustomerMergeServiceIdentity CustomerMergeService = "identity"
	// Supply moves the source's favourites.
	CustomerMergeServiceSupply CustomerMergeService = "supply"
	// Notification moves the source's preferences and inbox.
	CustomerMergeServiceNotification CustomerMergeService = "notification"
)

// IsValid reports whether s is a known CustomerMergeService value.
func (s CustomerMergeService) IsValid() bool {
	switch s {
	case CustomerMergeServiceCustomers, CustomerMergeServiceOrders,
		CustomerMergeServicePricing, CustomerMergeServicePayments,
		CustomerMergeServiceIdentity, CustomerMergeServiceSupply,
		CustomerMergeServiceNotification:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s CustomerMergeService) String() string { return string(s) }
