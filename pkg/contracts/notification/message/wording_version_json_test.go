package message_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message"
)

// Wire shape only: Notification owns wording routes, limits, validation and
// storage.
func TestWordingVersionRoundTripKeepsTexts(t *testing.T) {
	at := time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC)
	original := message.WordingVersion{
		ID:          "wording-1",
		CountryCode: "AU",
		TopicCode:   "app_update_available",
		Name:        "New app version",
		Texts: []message.WordingText{
			{
				Language: "en", PushTitle: "Potato Mart 3.2 is here", PushBody: "Update for the latest features.",
				InboxTitle: "Potato Mart 3.2 is here", InboxBody: "See what is new.", InboxButtonLabel: "Update",
				SMSBody: "Potato Mart 3.2 is here.", EmailSubject: "Potato Mart 3.2",
			},
			{Language: "zh-TW", PushTitle: "Potato Mart 3.2 已推出"},
		},
		AuditFields: audit.AuditFields{CreatedAt: at, CreatedBy: "staff@example.com", UpdatedAt: at, UpdatedBy: "staff@example.com"},
	}
	body, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(body, &keys); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"id", "country_code", "topic_code", "name", "texts", "created_at", "created_by", "updated_at", "updated_by"} {
		if _, ok := keys[key]; !ok {
			t.Errorf("wording version JSON missing %s: %s", key, body)
		}
	}
	if len(keys) != 9 {
		t.Errorf("wording version exposes %d keys, want 9: %s", len(keys), body)
	}
	var texts []map[string]json.RawMessage
	if err := json.Unmarshal(keys["texts"], &texts); err != nil || len(texts) != 2 {
		t.Fatalf("texts = %s, err=%v", keys["texts"], err)
	}
	for _, key := range []string{"language", "push_title", "push_body", "inbox_title", "inbox_body", "inbox_button_label", "sms_body", "email_subject"} {
		if _, ok := texts[0][key]; !ok {
			t.Errorf("wording text JSON missing %s: %s", key, keys["texts"])
		}
	}
	var decoded message.WordingVersion
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip lost data: %s", body)
	}
}

func TestWordingTextOmitsEmptyParts(t *testing.T) {
	want := `{"language":"zh-CN","sms_body":"Potato Mart 3.2 已推出"}`
	got, err := json.Marshal(message.WordingText{Language: "zh-CN", SMSBody: "Potato Mart 3.2 已推出"})
	if err != nil || string(got) != want {
		t.Fatalf("wording text JSON = %s, err=%v; want %s", got, err, want)
	}
	want = `{"id":"","country_code":"","topic_code":"","name":"","texts":null,"created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`
	got, err = json.Marshal(message.WordingVersion{})
	if err != nil || string(got) != want {
		t.Fatalf("empty wording version JSON = %s, err=%v; want %s", got, err, want)
	}
}
