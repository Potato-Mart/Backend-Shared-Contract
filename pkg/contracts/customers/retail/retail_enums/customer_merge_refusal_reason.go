package retail_enums

// CustomerMergeRefusalReason is the stable snake_case reason a service
// refuses to merge two retail customers. Only the target may hold an Identity
// sign-in. The source_* reasons name state on the source customer that must
// finish or be cleared first; peer_unavailable means a peer could not answer
// the preview, so the merge is refused rather than assumed safe.
type CustomerMergeRefusalReason string

const (
	CustomerMergeRefusalReasonSameCustomer                   CustomerMergeRefusalReason = "same_customer"
	CustomerMergeRefusalReasonCustomerNotFound               CustomerMergeRefusalReason = "customer_not_found"
	CustomerMergeRefusalReasonCustomerClosed                 CustomerMergeRefusalReason = "customer_closed"
	CustomerMergeRefusalReasonWholesaleCustomer              CustomerMergeRefusalReason = "wholesale_customer"
	CustomerMergeRefusalReasonBothHaveSignIn                 CustomerMergeRefusalReason = "both_have_sign_in"
	CustomerMergeRefusalReasonSourceHasSignIn                CustomerMergeRefusalReason = "source_has_sign_in"
	CustomerMergeRefusalReasonLegalHold                      CustomerMergeRefusalReason = "legal_hold"
	CustomerMergeRefusalReasonRetentionPeriod                CustomerMergeRefusalReason = "retention_period"
	CustomerMergeRefusalReasonClosureInProgress              CustomerMergeRefusalReason = "closure_in_progress"
	CustomerMergeRefusalReasonMergeInProgress                CustomerMergeRefusalReason = "merge_in_progress"
	CustomerMergeRefusalReasonSourceOpenOrders               CustomerMergeRefusalReason = "source_open_orders"
	CustomerMergeRefusalReasonSourceActiveCarts              CustomerMergeRefusalReason = "source_active_carts"
	CustomerMergeRefusalReasonSourceActiveSubscription       CustomerMergeRefusalReason = "source_active_subscription"
	CustomerMergeRefusalReasonSourceOpenGroupOrder           CustomerMergeRefusalReason = "source_open_group_order"
	CustomerMergeRefusalReasonSourceSavedPaymentMethod       CustomerMergeRefusalReason = "source_saved_payment_method"
	CustomerMergeRefusalReasonSourcePointsInFlight           CustomerMergeRefusalReason = "source_points_in_flight"
	CustomerMergeRefusalReasonSourceActivePointReservations  CustomerMergeRefusalReason = "source_active_point_reservations"
	CustomerMergeRefusalReasonSourcePendingRewardRedemption  CustomerMergeRefusalReason = "source_pending_reward_redemption"
	CustomerMergeRefusalReasonSourceActiveBenefitReservation CustomerMergeRefusalReason = "source_active_benefit_reservation"
	CustomerMergeRefusalReasonPeerUnavailable                CustomerMergeRefusalReason = "peer_unavailable"
)

// IsValid reports whether r is a known CustomerMergeRefusalReason value.
func (r CustomerMergeRefusalReason) IsValid() bool {
	switch r {
	case CustomerMergeRefusalReasonSameCustomer,
		CustomerMergeRefusalReasonCustomerNotFound,
		CustomerMergeRefusalReasonCustomerClosed,
		CustomerMergeRefusalReasonWholesaleCustomer,
		CustomerMergeRefusalReasonBothHaveSignIn,
		CustomerMergeRefusalReasonSourceHasSignIn,
		CustomerMergeRefusalReasonLegalHold,
		CustomerMergeRefusalReasonRetentionPeriod,
		CustomerMergeRefusalReasonClosureInProgress,
		CustomerMergeRefusalReasonMergeInProgress,
		CustomerMergeRefusalReasonSourceOpenOrders,
		CustomerMergeRefusalReasonSourceActiveCarts,
		CustomerMergeRefusalReasonSourceActiveSubscription,
		CustomerMergeRefusalReasonSourceOpenGroupOrder,
		CustomerMergeRefusalReasonSourceSavedPaymentMethod,
		CustomerMergeRefusalReasonSourcePointsInFlight,
		CustomerMergeRefusalReasonSourceActivePointReservations,
		CustomerMergeRefusalReasonSourcePendingRewardRedemption,
		CustomerMergeRefusalReasonSourceActiveBenefitReservation,
		CustomerMergeRefusalReasonPeerUnavailable:
		return true
	}
	return false
}

// String returns the wire value for r.
func (r CustomerMergeRefusalReason) String() string { return string(r) }
