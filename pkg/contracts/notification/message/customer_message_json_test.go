package message_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message/message_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/push"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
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
			[]string{"topic_code", "scheduled_at", "sent_at", "delivery", "source_campaign_code", "channels", "channel_contents"},
		},
		{
			message.CustomerMessageSummary{},
			[]string{"code", "country_code", "title", "channel", "status", "recipient_count", "updated_at", "revision"},
			[]string{"updated_by", "sent_at", "scheduled_at", "source_campaign_code"},
		},
		{
			message.CustomerMessageAudience{},
			[]string{"gender", "include_unset_gender", "orders"},
			[]string{"states", "customer_groups", "customer_list_id", "groups", "exclude"},
		},
		{
			message.CustomerMessageAudienceGroup{},
			[]string{"gender", "include_unset_gender", "orders"},
			[]string{"states", "customer_groups", "customer_list_id"},
		},
		{
			message.CustomerMessageOrderRule{Mode: message_enums.AudienceOrderModeNever},
			[]string{"mode"},
			[]string{"min_count", "from", "to"},
		},
		{
			message.CustomerMessageOrderRule{Mode: message_enums.AudienceOrderModeNone},
			[]string{"mode"},
			[]string{"min_count", "from", "to"},
		},
		{
			message.CustomerMessageDeliveryRun{},
			[]string{"run_id", "kind", "scope", "started_at", "status", "sent_to", "delivered", "failed", "skipped"},
			[]string{"completed_at", "by_channel"},
		},
		{
			message.CustomerMessageDeliverySummary{},
			[]string{"sent_to", "delivered", "failed", "skipped", "runs"},
			[]string{"by_channel"},
		},
		{
			message.CustomerMessageChannelCounts{},
			[]string{"channel", "sent_to", "delivered", "failed", "skipped"},
			nil,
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

func TestCustomerMessageAudienceGroupsRoundTrip(t *testing.T) {
	from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	original := message.CustomerMessageAudience{
		Gender: message_enums.AudienceGenderAny,
		Orders: message.CustomerMessageOrderRule{Mode: message_enums.AudienceOrderModeNone},
		Groups: []message.CustomerMessageAudienceGroup{
			{
				States: []string{"NSW"},
				Gender: message_enums.AudienceGenderFemale,
				Orders: message.CustomerMessageOrderRule{
					Mode: message_enums.AudienceOrderModeAtMost, MinCount: 1, From: &from, To: &to,
				},
			},
			{
				Gender:             message_enums.AudienceGenderMale,
				IncludeUnsetGender: true,
				Orders:             message.CustomerMessageOrderRule{Mode: message_enums.AudienceOrderModeNone},
			},
		},
		Exclude: []message.CustomerMessageAudienceGroup{{
			Gender: message_enums.AudienceGenderAny,
			Orders: message.CustomerMessageOrderRule{Mode: message_enums.AudienceOrderModeNever, From: &from, To: &to},
		}},
	}
	body, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded message.CustomerMessageAudience
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("audience groups did not round-trip:\n got %+v\nwant %+v", decoded, original)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"gender", "include_unset_gender", "orders", "groups", "exclude"} {
		if _, present := fields[key]; !present {
			t.Errorf("audience is missing %q in %s", key, body)
		}
	}
	if _, present := fields["states"]; present {
		t.Errorf("grouped audience must omit the empty flat states: %s", body)
	}
	var groups []map[string]json.RawMessage
	if err := json.Unmarshal(fields["groups"], &groups); err != nil || len(groups) != 2 {
		t.Fatalf("groups = %s, err=%v", fields["groups"], err)
	}
	for _, key := range []string{"states", "gender", "include_unset_gender", "orders"} {
		if _, present := groups[0][key]; !present {
			t.Errorf("group is missing %q in %s", key, fields["groups"])
		}
	}
	var orders map[string]json.RawMessage
	if err := json.Unmarshal(groups[0]["orders"], &orders); err != nil {
		t.Fatal(err)
	}
	if string(orders["mode"]) != `"at_most"` || string(orders["min_count"]) != "1" {
		t.Errorf("at_most order rule = %s", groups[0]["orders"])
	}
}

// Audiences saved before v53.79.0 name no customer groups and must keep their
// exact bytes.
func TestCustomerMessageAudienceWithoutCustomerGroupsKeepsItsJSON(t *testing.T) {
	for name, raw := range map[string]string{
		"flat":            `{"states":["NSW","VIC"],"gender":"female","include_unset_gender":true,"orders":{"mode":"count","min_count":2,"from":"2026-06-01T00:00:00Z","to":"2026-12-01T00:00:00Z"}}`,
		"everyone":        `{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"}}`,
		"groups, exclude": `{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"groups":[{"states":["NSW"],"gender":"female","include_unset_gender":false,"orders":{"mode":"none"}}],"exclude":[{"gender":"any","include_unset_gender":false,"orders":{"mode":"never","from":"2026-06-01T00:00:00Z","to":"2026-12-01T00:00:00Z"}}]}`,
	} {
		var audience message.CustomerMessageAudience
		if err := json.Unmarshal([]byte(raw), &audience); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, err := json.Marshal(audience)
		if err != nil || string(got) != raw {
			t.Errorf("%s: JSON = %s, err=%v; want %s", name, got, err, raw)
		}
	}
	// An empty list is written like no list.
	for _, value := range []any{
		message.CustomerMessageAudience{CustomerGroups: []message_enums.AudienceCustomerGroup{}},
		message.CustomerMessageAudienceGroup{CustomerGroups: []message_enums.AudienceCustomerGroup{}},
	} {
		want := `{"gender":"","include_unset_gender":false,"orders":{"mode":""}}`
		got, err := json.Marshal(value)
		if err != nil || string(got) != want {
			t.Errorf("%T JSON = %s, err=%v; want %s", value, got, err, want)
		}
	}
}

func TestCustomerMessageAudienceCustomerGroupsRoundTrip(t *testing.T) {
	raw := `{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"customer_groups":["loyal","slipping"],"groups":[{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"customer_groups":["new"]}],"exclude":[{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"customer_groups":["lost","regular"]}]}`
	var audience message.CustomerMessageAudience
	if err := json.Unmarshal([]byte(raw), &audience); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(audience.CustomerGroups, []message_enums.AudienceCustomerGroup{message_enums.AudienceCustomerGroupLoyal, message_enums.AudienceCustomerGroupSlipping}) ||
		!reflect.DeepEqual(audience.Groups[0].CustomerGroups, []message_enums.AudienceCustomerGroup{message_enums.AudienceCustomerGroupNew}) ||
		!reflect.DeepEqual(audience.Exclude[0].CustomerGroups, []message_enums.AudienceCustomerGroup{message_enums.AudienceCustomerGroupLost, message_enums.AudienceCustomerGroupRegular}) {
		t.Fatalf("customer groups did not decode: %+v", audience)
	}
	got, err := json.Marshal(audience)
	if err != nil || string(got) != raw {
		t.Fatalf("JSON = %s, err=%v; want %s", got, err, raw)
	}
}

// v53.80.0: an audience may name a stored customer list, flat or in a group.
// Audiences without one keep their exact JSON (covered above).
func TestCustomerMessageAudienceCustomerListRoundTrip(t *testing.T) {
	raw := `{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"customer_list_id":"cl-0123456789abcdef","exclude":[{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"customer_list_id":"cl-fedcba9876543210"}]}`
	var audience message.CustomerMessageAudience
	if err := json.Unmarshal([]byte(raw), &audience); err != nil {
		t.Fatal(err)
	}
	if audience.CustomerListID != "cl-0123456789abcdef" || audience.Exclude[0].CustomerListID != "cl-fedcba9876543210" {
		t.Fatalf("customer lists did not decode: %+v", audience)
	}
	got, err := json.Marshal(audience)
	if err != nil || string(got) != raw {
		t.Fatalf("JSON = %s, err=%v; want %s", got, err, raw)
	}
	grouped := `{"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"groups":[{"states":["VIC"],"gender":"any","include_unset_gender":false,"orders":{"mode":"none"},"customer_list_id":"cl-0123456789abcdef"}]}`
	var withGroups message.CustomerMessageAudience
	if err := json.Unmarshal([]byte(grouped), &withGroups); err != nil {
		t.Fatal(err)
	}
	if withGroups.CustomerListID != "" || withGroups.Groups[0].CustomerListID != "cl-0123456789abcdef" {
		t.Fatalf("grouped customer list did not decode: %+v", withGroups)
	}
	if got, err := json.Marshal(withGroups); err != nil || string(got) != grouped {
		t.Fatalf("JSON = %s, err=%v; want %s", got, err, grouped)
	}
}

// v53.94.0: a message may be sent on several channels, with one content per
// channel and delivery counts split by channel. Channel and Content stay the
// first channel.
func TestCustomerMessageChannelsRoundTrip(t *testing.T) {
	started := time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC)
	content := func(channel notification_enums.NotificationChannel, variant template.LocalizedNotificationContent) template.NotificationContent {
		variant.Language = "en"
		variant.Origin = template_enums.TemplateContentOriginAuthored
		return template.NotificationContent{
			SchemaVersion: 1, Channel: channel, SourceLanguage: "en",
			Placeholders: []template.TemplatePlaceholder{}, Variants: []template.LocalizedNotificationContent{variant},
		}
	}
	pushContent := content(notification_enums.NotificationChannelPush, template.LocalizedNotificationContent{
		Push: &push.PushNotification{Title: "Potato Mart 3.2", Body: "Update now"},
	})
	inbox := content(notification_enums.NotificationChannelInApp, template.LocalizedNotificationContent{
		InApp: &template.InAppContent{Title: "Potato Mart 3.2", Body: "New in this version", ButtonLabel: "Update"},
	})
	counts := func(sentTo, delivered int) message.CustomerMessageDeliveryCounts {
		return message.CustomerMessageDeliveryCounts{SentTo: sentTo, Delivered: delivered}
	}
	original := message.CustomerMessage{
		Code:            "CM-2",
		CountryCode:     "AU",
		Title:           "App 3.2",
		Channel:         notification_enums.NotificationChannelPush,
		TopicCode:       "app_update_available",
		Content:         pushContent,
		Channels:        []notification_enums.NotificationChannel{notification_enums.NotificationChannelPush, notification_enums.NotificationChannelInApp},
		ChannelContents: []template.NotificationContent{pushContent, inbox},
		Status:          message_enums.CustomerMessageStatusSent,
		SentAt:          &started,
		Delivery: &message.CustomerMessageDeliverySummary{
			CustomerMessageDeliveryCounts: counts(150, 140),
			Runs: []message.CustomerMessageDeliveryRun{{
				RunID: "run-1", Kind: message_enums.CustomerMessageRunKindSend, Scope: message_enums.CustomerMessageRunScopeAll,
				StartedAt: started, Status: message_enums.CustomerMessageRunStatusSending,
				CustomerMessageDeliveryCounts: counts(150, 140),
				ByChannel: []message.CustomerMessageChannelCounts{
					{Channel: notification_enums.NotificationChannelPush, CustomerMessageDeliveryCounts: counts(100, 90)},
					{Channel: notification_enums.NotificationChannelInApp, CustomerMessageDeliveryCounts: counts(150, 150)},
				},
			}},
			ByChannel: []message.CustomerMessageChannelCounts{
				{Channel: notification_enums.NotificationChannelPush, CustomerMessageDeliveryCounts: counts(100, 90)},
				{Channel: notification_enums.NotificationChannelInApp, CustomerMessageDeliveryCounts: counts(150, 150)},
			},
		},
	}
	body, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded message.CustomerMessage
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip lost data: %s", body)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["channels"]) != `["push","in_app"]` {
		t.Errorf("channels = %s", fields["channels"])
	}
	var contents []map[string]json.RawMessage
	if err := json.Unmarshal(fields["channel_contents"], &contents); err != nil || len(contents) != 2 ||
		string(contents[0]["channel"]) != `"push"` || string(contents[1]["channel"]) != `"in_app"` {
		t.Fatalf("channel_contents = %s, err=%v", fields["channel_contents"], err)
	}
	var delivery struct {
		ByChannel []map[string]json.RawMessage `json:"by_channel"`
		Runs      []struct {
			ByChannel []map[string]json.RawMessage `json:"by_channel"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(fields["delivery"], &delivery); err != nil || len(delivery.ByChannel) != 2 ||
		len(delivery.Runs) != 1 || len(delivery.Runs[0].ByChannel) != 2 {
		t.Fatalf("delivery by_channel = %s, err=%v", fields["delivery"], err)
	}
	for _, key := range []string{"channel", "sent_to", "delivered", "failed", "skipped"} {
		if _, present := delivery.ByChannel[1][key]; !present {
			t.Errorf("channel counts must be flat; missing %q in %s", key, fields["delivery"])
		}
		if _, present := delivery.Runs[0].ByChannel[0][key]; !present {
			t.Errorf("run channel counts must be flat; missing %q in %s", key, fields["delivery"])
		}
	}
}

// Delivery written before v53.94.0 has no by_channel and keeps its exact bytes.
func TestCustomerMessageDeliveryWithoutChannelsKeepsItsJSON(t *testing.T) {
	raw := `{"sent_to":110,"delivered":108,"failed":2,"skipped":10,"runs":[{"run_id":"run-1","kind":"send","scope":"all","started_at":"2026-12-09T01:00:00Z","status":"completed","sent_to":110,"delivered":108,"failed":2,"skipped":10}]}`
	var summary message.CustomerMessageDeliverySummary
	if err := json.Unmarshal([]byte(raw), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.ByChannel != nil || summary.Runs[0].ByChannel != nil {
		t.Fatalf("by_channel decoded from nothing: %+v", summary)
	}
	got, err := json.Marshal(summary)
	if err != nil || string(got) != raw {
		t.Fatalf("JSON = %s, err=%v; want %s", got, err, raw)
	}
}
