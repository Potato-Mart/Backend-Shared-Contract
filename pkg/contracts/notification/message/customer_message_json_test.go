package message_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
)

// These checks pin the wire shape only. Notification owns validation,
// audience resolution, scheduling and delivery counting.
func TestCustomerMessageRoundTripKeepsAudienceAndDelivery(t *testing.T) {
	from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	started := time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)
	completed := started.Add(5 * time.Minute)
	original := message.CustomerMessage{
		Code:        "CM-1",
		CountryCode: "AU",
		Title:       "Summer sale",
		Channel:     notification_enums.NotificationChannelPush,
		TopicCode:   "offers_news",
		Audience: message.CustomerMessageAudience{
			States:             []string{"NSW", "VIC"},
			Gender:             message_enums.AudienceGenderFemale,
			IncludeUnsetGender: true,
			Orders: message.CustomerMessageOrderRule{
				Mode: message_enums.AudienceOrderModeCount, MinCount: 2, From: &from, To: &to,
			},
		},
		Status:         message_enums.CustomerMessageStatusSent,
		RecipientCount: 120,
		SentAt:         &started,
		Delivery: &message.CustomerMessageDeliverySummary{
			CustomerMessageDeliveryCounts: message.CustomerMessageDeliveryCounts{SentTo: 110, Delivered: 108, Failed: 2, Skipped: 10},
			Runs: []message.CustomerMessageDeliveryRun{{
				RunID: "run-1", Kind: message_enums.CustomerMessageRunKindSend, Scope: message_enums.CustomerMessageRunScopeAll,
				StartedAt: started, CompletedAt: &completed, Status: message_enums.CustomerMessageRunStatusCompleted,
				CustomerMessageDeliveryCounts: message.CustomerMessageDeliveryCounts{SentTo: 110, Delivered: 105, Failed: 5, Skipped: 10},
			}},
		},
		Revision: 4,
	}
	body, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded message.CustomerMessage
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.Audience, original.Audience) || !reflect.DeepEqual(decoded.Delivery, original.Delivery) ||
		decoded.Title != original.Title || decoded.Revision != 4 || decoded.RecipientCount != 120 {
		t.Fatalf("round trip lost data: %s", body)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	var delivery map[string]json.RawMessage
	if err := json.Unmarshal(fields["delivery"], &delivery); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"sent_to", "delivered", "failed", "skipped", "runs"} {
		if _, present := delivery[key]; !present {
			t.Errorf("delivery totals must be flat; missing %q in %s", key, fields["delivery"])
		}
	}
	var runs []map[string]json.RawMessage
	if err := json.Unmarshal(delivery["runs"], &runs); err != nil || len(runs) != 1 {
		t.Fatalf("runs = %s, err=%v", delivery["runs"], err)
	}
	for _, key := range []string{"run_id", "kind", "scope", "started_at", "completed_at", "status", "sent_to", "delivered", "failed", "skipped"} {
		if _, present := runs[0][key]; !present {
			t.Errorf("run is missing %q", key)
		}
	}
}

func TestCustomerMessageRequiredAndOptionalKeys(t *testing.T) {
	cases := []struct {
		value    any
		required []string
		omitted  []string
	}{
		{
			message.CustomerMessage{},
			[]string{"code", "country_code", "title", "channel", "audience", "content", "status", "recipient_count", "revision", "created_at", "updated_at"},
			[]string{"topic_code", "scheduled_at", "sent_at", "delivery"},
		},
		{
			message.CustomerMessageSummary{},
			[]string{"code", "country_code", "title", "channel", "status", "recipient_count", "updated_at", "revision"},
			[]string{"updated_by", "sent_at", "scheduled_at"},
		},
		{
			message.CustomerMessageAudience{},
			[]string{"gender", "include_unset_gender", "orders"},
			[]string{"states"},
		},
		{
			message.CustomerMessageOrderRule{Mode: message_enums.AudienceOrderModeNone},
			[]string{"mode"},
			[]string{"min_count", "from", "to"},
		},
		{
			message.CustomerMessageDeliveryRun{},
			[]string{"run_id", "kind", "scope", "started_at", "status", "sent_to", "delivered", "failed", "skipped"},
			[]string{"completed_at"},
		},
		{
			message.CustomerMessageHistoryEvent{},
			[]string{"id", "type", "actor", "at"},
			[]string{"changed_fields", "detail", "recipient_count"},
		},
	}
	for _, tc := range cases {
		body, err := json.Marshal(tc.value)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			t.Fatal(err)
		}
		for _, key := range tc.required {
			if _, present := fields[key]; !present {
				t.Errorf("%T must serialize %q even when zero", tc.value, key)
			}
		}
		for _, key := range tc.omitted {
			if _, present := fields[key]; present {
				t.Errorf("%T must omit empty %q", tc.value, key)
			}
		}
	}
}

func TestCustomerMessageHistoryEventJSON(t *testing.T) {
	event := message.CustomerMessageHistoryEvent{
		ID:            "evt-1",
		Type:          message_enums.CustomerMessageEventTypeEdited,
		Actor:         "staff@example.com",
		At:            time.Date(2026, 12, 9, 2, 0, 0, 0, time.UTC),
		ChangedFields: []message_enums.CustomerMessageField{message_enums.CustomerMessageFieldTitle, message_enums.CustomerMessageFieldAudience},
	}
	want := `{"id":"evt-1","type":"edited","actor":"staff@example.com","at":"2026-12-09T02:00:00Z","changed_fields":["title","audience"]}`
	got, err := json.Marshal(event)
	if err != nil || string(got) != want {
		t.Fatalf("history JSON = %s, err=%v; want %s", got, err, want)
	}
}
