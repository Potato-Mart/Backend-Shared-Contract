package message

// WordingText is a WordingVersion's wording in one language. Language is en,
// zh-TW or zh-CN. Each other field is the text for one part of a message and
// is empty when the version has no wording for it: PushTitle and PushBody for
// a push notification; InboxTitle, InboxBody and InboxButtonLabel for an
// in-app inbox item; SMSBody for an SMS; EmailSubject for an email subject.
// Importing fills only the parts that have wording and never changes links,
// images or the audience.
type WordingText struct {
	Language         string `json:"language"`
	PushTitle        string `json:"push_title,omitempty"`
	PushBody         string `json:"push_body,omitempty"`
	InboxTitle       string `json:"inbox_title,omitempty"`
	InboxBody        string `json:"inbox_body,omitempty"`
	InboxButtonLabel string `json:"inbox_button_label,omitempty"`
	SMSBody          string `json:"sms_body,omitempty"`
	EmailSubject     string `json:"email_subject,omitempty"`
}
