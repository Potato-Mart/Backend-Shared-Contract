package message_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/core/notification_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/message"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"
)

// Wire shape only: Notification owns design routes, validation and storage.
func TestEmailDesignRoundTripKeepsEmailContent(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
	heading := "Summer sale"
	original := message.EmailDesign{
		ID:          "design-1",
		CountryCode: "AU",
		Name:        "Promo with socials",
		Content: template.NotificationContent{
			SchemaVersion:  1,
			Channel:        notification_enums.NotificationChannelEmail,
			SourceLanguage: "en",
			Placeholders:   []template.TemplatePlaceholder{},
			Variants: []template.LocalizedNotificationContent{{
				Language: "en",
				Origin:   template_enums.TemplateContentOriginAuthored,
				Email: &template.EmailTemplateContent{Subject: "Summer", Blocks: []template.EmailTemplateBlock{
					{ID: "title", Kind: template_enums.EmailTemplateBlockKindHeading, Text: &heading},
					{ID: "social", Kind: template_enums.EmailTemplateBlockKindSocialLinks, SocialLinks: []template.EmailSocialLink{
						{Platform: template_enums.EmailSocialPlatformTikTok, URL: "https://tiktok.com/@potatomart"},
					}},
				}},
			}},
			EmailTheme: &template.EmailTemplateTheme{},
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
	for _, key := range []string{"id", "country_code", "name", "content", "created_at", "created_by", "updated_at", "updated_by"} {
		if _, ok := keys[key]; !ok {
			t.Errorf("email design JSON missing %s: %s", key, body)
		}
	}
	if len(keys) != 8 {
		t.Errorf("email design exposes %d keys, want 8: %s", len(keys), body)
	}
	var decoded message.EmailDesign
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip lost data: %s", body)
	}
}
