// Package message defines staff-authored customer messages: a message sent on
// one or more channels (push, in-app inbox, email and SMS) to customers chosen
// by saved audience rules, with its delivery summary and history.
// Notification owns their routes, request bodies, validation, audience
// resolution, scheduling, sending, storage and authorization.
//
// Request bodies are Notification DTOs, not contract types. The values they
// carry use this package's vocabulary: a resend names a
// message_enums.CustomerMessageRunScope (failed or all); a test send names one
// language variant (en, zh-TW or zh-CN) and may name one of the message's
// channels (by default the first); a send may carry a future UTC
// scheduled_at, and without one it starts at once; an unschedule has no body
// and returns the message to draft.
//
// A sent message is read only. To change it, staff copy it into a new draft.
//
// EmailDesign is a reusable email layout staff start a new email message
// from; it is never sent and is not a notification template.
//
// WordingVersion is a reusable version of a topic's message wording that staff
// import into a message's text; it is never sent and is not a notification
// template.
package message
