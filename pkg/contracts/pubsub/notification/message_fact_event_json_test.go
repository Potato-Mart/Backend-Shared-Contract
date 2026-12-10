package notification_test

import (
	"testing"
	"time"

	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/notification"
)

func TestMessageDeliveryFactRoundTrip(t *testing.T) {
	occurredAt := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.MessageDeliveryFact{
		FactID:         "fact-1",
		CountryCode:    "AU",
		MessageCode:    "CM-1",
		RunID:          "run-1",
		RecipientKey:   "hmac-1",
		Channel:        "email",
		Outcome:        "bounced",
		Reason:         "mailbox_unavailable",
		FactOccurredAt: occurredAt,
	}, "fact_id", "country_code", "message_code", "run_id", "recipient_key", "channel", "outcome", "reason", "fact_occurred_at")

	// A plain outcome omits the empty reason.
	assertV5358RoundTrip(t, event.MessageDeliveryFact{
		FactID: "fact-2", CountryCode: "AU", MessageCode: "CM-1", RunID: "run-1",
		RecipientKey: "hmac-1", Channel: "push", Outcome: "sent", FactOccurredAt: occurredAt,
	}, "fact_id", "country_code", "message_code", "run_id", "recipient_key", "channel", "outcome", "fact_occurred_at")
}

func TestMessageEngagementFactRoundTrip(t *testing.T) {
	occurredAt := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	assertV5358RoundTrip(t, event.MessageEngagementFact{
		FactID:         "fact-3",
		CountryCode:    "AU",
		MessageCode:    "CM-1",
		RunID:          "run-1",
		RecipientKey:   "hmac-1",
		Channel:        "email",
		Kind:           "click",
		BlockID:        "block-2",
		BlockType:      "products",
		LinkIndex:      3,
		TargetHost:     "www.example.com",
		BotSuspected:   true,
		UserAgentClass: "scanner",
		FactOccurredAt: occurredAt,
	}, "fact_id", "country_code", "message_code", "run_id", "recipient_key", "channel", "kind",
		"block_id", "block_type", "link_index", "target_host", "bot_suspected", "user_agent_class", "fact_occurred_at")

	// An open keeps bot_suspected on the wire as an explicit false and omits
	// the click-only fields.
	assertV5358RoundTrip(t, event.MessageEngagementFact{
		FactID: "fact-4", CountryCode: "AU", MessageCode: "CM-1", RunID: "run-1",
		RecipientKey: "hmac-1", Channel: "email", Kind: "open", FactOccurredAt: occurredAt,
	}, "fact_id", "country_code", "message_code", "run_id", "recipient_key", "channel", "kind", "bot_suspected", "fact_occurred_at")
}
