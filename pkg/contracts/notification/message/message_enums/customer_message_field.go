package message_enums

// CustomerMessageField is a stable key for one editable part of a customer
// message, listed by an edited history entry: title, channel, topic, the push
// title, body and target, the email subject, preheader (preview text) and
// blocks, the audience rules, and the translated variants.
type CustomerMessageField string

const (
	CustomerMessageFieldTitle        CustomerMessageField = "title"
	CustomerMessageFieldChannel      CustomerMessageField = "channel"
	CustomerMessageFieldTopic        CustomerMessageField = "topic"
	CustomerMessageFieldPushTitle    CustomerMessageField = "push_title"
	CustomerMessageFieldPushBody     CustomerMessageField = "push_body"
	CustomerMessageFieldPushTarget   CustomerMessageField = "push_target"
	CustomerMessageFieldSubject      CustomerMessageField = "subject"
	CustomerMessageFieldPreheader    CustomerMessageField = "preheader"
	CustomerMessageFieldEmailBlocks  CustomerMessageField = "email_blocks"
	CustomerMessageFieldAudience     CustomerMessageField = "audience"
	CustomerMessageFieldTranslations CustomerMessageField = "translations"
)

// IsValid reports whether the value is a supported CustomerMessageField.
func (v CustomerMessageField) IsValid() bool {
	switch v {
	case CustomerMessageFieldTitle, CustomerMessageFieldChannel, CustomerMessageFieldTopic, CustomerMessageFieldPushTitle, CustomerMessageFieldPushBody, CustomerMessageFieldPushTarget, CustomerMessageFieldSubject, CustomerMessageFieldPreheader, CustomerMessageFieldEmailBlocks, CustomerMessageFieldAudience, CustomerMessageFieldTranslations:
		return true
	}
	return false
}

// String returns the wire value.
func (v CustomerMessageField) String() string { return string(v) }
