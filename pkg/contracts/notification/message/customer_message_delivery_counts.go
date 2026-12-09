package message

// CustomerMessageDeliveryCounts counts recipients by outcome.
//
// SentTo is the number of recipients the message was handed to a provider
// for. Delivered and Failed split SentTo by the provider's outcome; a
// recipient whose outcome is not yet known is in neither. Skipped counts
// audience members who were not sent to, such as customers without consent or
// without a usable email address or device.
type CustomerMessageDeliveryCounts struct {
	SentTo    int `json:"sent_to"`
	Delivered int `json:"delivered"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
}
