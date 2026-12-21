package message

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
)

// WordingVersion is one staff-saved version of ready-made customer message
// wording for a topic, such as "New app version" for app updates. Staff
// import a version into a message to fill its text; the import copies the
// text, and later changes to the version do not change that message. A
// version is never sent itself and is not a notification template.
//
// ID is the version's immutable identifier within CountryCode. TopicCode is
// the open Notification topic the wording is for. Name is the staff-facing
// label shown when choosing a version, never sent to customers. Texts holds
// the wording per language, each language at most once. AuditFields.UpdatedBy
// and CreatedBy are staff email addresses. Notification owns the routes,
// limits, validation, storage and authorization.
type WordingVersion struct {
	ID          string                `json:"id"`
	CountryCode geography.CountryCode `json:"country_code"`
	TopicCode   string                `json:"topic_code"`
	Name        string                `json:"name"`
	Texts       []WordingText         `json:"texts"`

	audit.AuditFields
}
