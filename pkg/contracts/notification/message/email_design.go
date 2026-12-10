package message

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template"
)

// EmailDesign is a reusable, staff-saved email layout that staff start a new
// email customer message from. It is separate from notification templates:
// it is never bound to a topic or system notification and is never sent
// itself. Starting a message from a design copies Content into the new
// message; later changes to the design do not change that message.
//
// ID is the design's immutable identifier within CountryCode. Name is the
// staff-facing label shown in lists, never sent to customers. Content has the
// same shape as CustomerMessage.Content, with Channel email: the block
// variants and the shared email_theme. AuditFields.UpdatedBy and CreatedBy
// are staff email addresses. Notification owns the routes, validation,
// storage and authorization.
type EmailDesign struct {
	ID          string                       `json:"id"`
	CountryCode geography.CountryCode        `json:"country_code"`
	Name        string                       `json:"name"`
	Content     template.NotificationContent `json:"content"`

	audit.AuditFields
}
