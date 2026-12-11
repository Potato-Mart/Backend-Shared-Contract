package enums_test

import (
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link/link_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
)

func TestNotificationCustomerMessageEnumWireValues(t *testing.T) {
	cases := []struct {
		name  string
		value stringEnum
		want  string
	}{
		{"LinkPageCodeHome", link_enums.LinkPageCodeHome, "home"},
		{"LinkPageCodeCart", link_enums.LinkPageCodeCart, "cart"},
		{"LinkPageCodeOrders", link_enums.LinkPageCodeOrders, "orders"},
		{"LinkPageCodeGiftCards", link_enums.LinkPageCodeGiftCards, "gift_cards"},
		{"LinkPageCodePoints", link_enums.LinkPageCodePoints, "points"},
		{"LinkPageCodeCategory", link_enums.LinkPageCodeCategory, "category"},
		{"LinkTargetKindCampaign", link_enums.LinkTargetKindCampaign, "campaign"},
		{"LinkTargetKindPromotion", link_enums.LinkTargetKindPromotion, "promotion"},
		{"LinkTargetKindCoupon", link_enums.LinkTargetKindCoupon, "coupon"},
		{"LinkTargetKindBrand", link_enums.LinkTargetKindBrand, "brand"},
		{"LinkTargetKindProduct", link_enums.LinkTargetKindProduct, "product"},
		{"LinkTargetKindSelection", link_enums.LinkTargetKindSelection, "selection"},
		{"LinkTargetKindPage", link_enums.LinkTargetKindPage, "page"},
		{"LinkTargetKindWeb", link_enums.LinkTargetKindWeb, "web"},
		{"AudienceCustomerGroupNew", message_enums.AudienceCustomerGroupNew, "new"},
		{"AudienceCustomerGroupRegular", message_enums.AudienceCustomerGroupRegular, "regular"},
		{"AudienceCustomerGroupLoyal", message_enums.AudienceCustomerGroupLoyal, "loyal"},
		{"AudienceCustomerGroupSlipping", message_enums.AudienceCustomerGroupSlipping, "slipping"},
		{"AudienceCustomerGroupLost", message_enums.AudienceCustomerGroupLost, "lost"},
		{"AudienceGenderAny", message_enums.AudienceGenderAny, "any"},
		{"AudienceGenderFemale", message_enums.AudienceGenderFemale, "female"},
		{"AudienceGenderMale", message_enums.AudienceGenderMale, "male"},
		{"AudienceGenderNonBinary", message_enums.AudienceGenderNonBinary, "non_binary"},
		{"AudienceOrderModeNone", message_enums.AudienceOrderModeNone, "none"},
		{"AudienceOrderModeCount", message_enums.AudienceOrderModeCount, "count"},
		{"AudienceOrderModeAtMost", message_enums.AudienceOrderModeAtMost, "at_most"},
		{"AudienceOrderModeNever", message_enums.AudienceOrderModeNever, "never"},
		{"CustomerMessageEventTypeCreated", message_enums.CustomerMessageEventTypeCreated, "created"},
		{"CustomerMessageEventTypeEdited", message_enums.CustomerMessageEventTypeEdited, "edited"},
		{"CustomerMessageEventTypeScheduled", message_enums.CustomerMessageEventTypeScheduled, "scheduled"},
		{"CustomerMessageEventTypeRescheduled", message_enums.CustomerMessageEventTypeRescheduled, "rescheduled"},
		{"CustomerMessageEventTypeUnscheduled", message_enums.CustomerMessageEventTypeUnscheduled, "unscheduled"},
		{"CustomerMessageEventTypeSent", message_enums.CustomerMessageEventTypeSent, "sent"},
		{"CustomerMessageEventTypeResent", message_enums.CustomerMessageEventTypeResent, "resent"},
		{"CustomerMessageEventTypeDeleted", message_enums.CustomerMessageEventTypeDeleted, "deleted"},
		{"CustomerMessageFieldTitle", message_enums.CustomerMessageFieldTitle, "title"},
		{"CustomerMessageFieldChannel", message_enums.CustomerMessageFieldChannel, "channel"},
		{"CustomerMessageFieldTopic", message_enums.CustomerMessageFieldTopic, "topic"},
		{"CustomerMessageFieldPushTitle", message_enums.CustomerMessageFieldPushTitle, "push_title"},
		{"CustomerMessageFieldPushBody", message_enums.CustomerMessageFieldPushBody, "push_body"},
		{"CustomerMessageFieldPushTarget", message_enums.CustomerMessageFieldPushTarget, "push_target"},
		{"CustomerMessageFieldSubject", message_enums.CustomerMessageFieldSubject, "subject"},
		{"CustomerMessageFieldPreheader", message_enums.CustomerMessageFieldPreheader, "preheader"},
		{"CustomerMessageFieldEmailBlocks", message_enums.CustomerMessageFieldEmailBlocks, "email_blocks"},
		{"CustomerMessageFieldAudience", message_enums.CustomerMessageFieldAudience, "audience"},
		{"CustomerMessageFieldTranslations", message_enums.CustomerMessageFieldTranslations, "translations"},
		{"CustomerMessageRunKindSend", message_enums.CustomerMessageRunKindSend, "send"},
		{"CustomerMessageRunKindResend", message_enums.CustomerMessageRunKindResend, "resend"},
		{"CustomerMessageRunScopeAll", message_enums.CustomerMessageRunScopeAll, "all"},
		{"CustomerMessageRunScopeFailed", message_enums.CustomerMessageRunScopeFailed, "failed"},
		{"CustomerMessageRunStatusQueued", message_enums.CustomerMessageRunStatusQueued, "queued"},
		{"CustomerMessageRunStatusSending", message_enums.CustomerMessageRunStatusSending, "sending"},
		{"CustomerMessageRunStatusCompleted", message_enums.CustomerMessageRunStatusCompleted, "completed"},
		{"CustomerMessageRunStatusFailed", message_enums.CustomerMessageRunStatusFailed, "failed"},
		{"CustomerMessageStatusDraft", message_enums.CustomerMessageStatusDraft, "draft"},
		{"CustomerMessageStatusScheduled", message_enums.CustomerMessageStatusScheduled, "scheduled"},
		{"CustomerMessageStatusSending", message_enums.CustomerMessageStatusSending, "sending"},
		{"CustomerMessageStatusSent", message_enums.CustomerMessageStatusSent, "sent"},
		{"CustomerMessageStatusFailed", message_enums.CustomerMessageStatusFailed, "failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.value.IsValid() || tc.value.String() != tc.want {
				t.Fatalf("enum valid=%v wire=%q, want true and %q", tc.value.IsValid(), tc.value.String(), tc.want)
			}
		})
	}
	for _, raw := range []string{"", "__invalid__", "ANY", " push ", "Web"} {
		invalid := []stringEnum{
			link_enums.LinkPageCode(raw),
			link_enums.LinkTargetKind(raw),
			message_enums.AudienceCustomerGroup(raw),
			message_enums.AudienceGender(raw),
			message_enums.AudienceOrderMode(raw),
			message_enums.CustomerMessageEventType(raw),
			message_enums.CustomerMessageField(raw),
			message_enums.CustomerMessageRunKind(raw),
			message_enums.CustomerMessageRunScope(raw),
			message_enums.CustomerMessageRunStatus(raw),
			message_enums.CustomerMessageStatus(raw),
		}
		for _, value := range invalid {
			if value.IsValid() || value.String() != raw {
				t.Errorf("%T(%q) must preserve but reject an unsupported value", value, raw)
			}
		}
	}
}
