package message

// CustomerMessageDeliverySummary reports a message's delivery across all of
// its runs.
//
// The embedded totals count each recipient once, by the outcome of the latest
// run that included them, so a recipient who failed and then succeeded on a
// resend counts as delivered, not failed. Runs lists every run, oldest first.
//
// ByChannel splits the totals by channel for a message sent on more than one
// channel, in the message's channel order. A recipient sent on two channels
// counts once in the totals and once in each channel's counts. It is empty
// for summaries written before v53.94.0.
type CustomerMessageDeliverySummary struct {
	CustomerMessageDeliveryCounts

	Runs      []CustomerMessageDeliveryRun   `json:"runs"`
	ByChannel []CustomerMessageChannelCounts `json:"by_channel,omitempty"`
}
