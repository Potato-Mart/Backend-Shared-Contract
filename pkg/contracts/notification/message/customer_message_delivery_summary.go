package message

// CustomerMessageDeliverySummary reports a message's delivery across all of
// its runs.
//
// The embedded totals count each recipient once, by the outcome of the latest
// run that included them, so a recipient who failed and then succeeded on a
// resend counts as delivered, not failed. Runs lists every run, oldest first.
type CustomerMessageDeliverySummary struct {
	CustomerMessageDeliveryCounts

	Runs []CustomerMessageDeliveryRun `json:"runs"`
}
