package customers_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers/bites_enums"
)

func TestBitesEventsRoundTrip(t *testing.T) {
	at := time.Date(2026, 12, 17, 1, 2, 3, 0, time.UTC)

	assertV5358RoundTrip(t, event.BitesPostPublishedEvent{
		PostID: "post-1", CreatorCustomerNumber: "RC-1", SKUCodes: []string{"SKU-1", "SKU-2"},
		Locale: "zh-TW", MarketCode: "AU-VIC", CountryCode: "AU", OccurredAt: at,
	}, "post_id", "creator_customer_number", "sku_codes", "locale", "market_code", "country_code", "occurred_at")
	assertV5358RoundTrip(t, event.BitesPostPublishedEvent{
		PostID: "post-1", CreatorCustomerNumber: "RC-1", OccurredAt: at,
	}, "post_id", "creator_customer_number", "occurred_at")
	assertV5358RoundTrip(t, event.BitesPostPublishedEvent{
		PostID: "post-1", CreatorCustomerNumber: "RC-1", SKUCodes: []string{"SKU-1"}, Locale: "zh-TW",
		TopicCode: "hotpot", TagCodes: []string{"spicy", "family-dinner"}, OccurredAt: at,
	}, "post_id", "creator_customer_number", "sku_codes", "locale", "topic_code", "tag_codes", "occurred_at")
	// A v53.90 emitter sends no topic or tags; they decode empty.
	var legacyPost event.BitesPostPublishedEvent
	if err := json.Unmarshal([]byte(`{"post_id":"post-0","creator_customer_number":"RC-1","occurred_at":"2026-12-17T01:02:03Z"}`), &legacyPost); err != nil || legacyPost.TopicCode != "" || legacyPost.TagCodes != nil {
		t.Fatalf("legacy post event must leave topic and tags empty: %+v %v", legacyPost, err)
	}

	assertV5358RoundTrip(t, event.BitesCommentCreatedEvent{
		CommentID: "comment-1", PostID: "post-1", PostCreatorCustomerNumber: "RC-1", AuthorCustomerNumber: "RC-2", OccurredAt: at,
	}, "comment_id", "post_id", "post_creator_customer_number", "author_customer_number", "occurred_at")
	assertV5358RoundTrip(t, event.BitesCommentCreatedEvent{
		CommentID: "comment-2", PostID: "post-1", PostCreatorCustomerNumber: "RC-1", AuthorCustomerNumber: "RC-3",
		ParentCommentID: "comment-1", ParentAuthorCustomerNumber: "RC-2", OccurredAt: at,
	}, "comment_id", "post_id", "post_creator_customer_number", "author_customer_number",
		"parent_comment_id", "parent_author_customer_number", "occurred_at")
	for _, counts := range []bool{true, false} {
		value := counts
		assertV5358RoundTrip(t, event.BitesCommentCreatedEvent{
			CommentID: "comment-3", PostID: "post-1", PostCreatorCustomerNumber: "RC-1", AuthorCustomerNumber: "RC-2",
			CountsForTasks: &value, OccurredAt: at,
		}, "comment_id", "post_id", "post_creator_customer_number", "author_customer_number", "counts_for_tasks", "occurred_at")
	}
	// An event from an emitter older than counts_for_tasks decodes with it nil,
	// which consumers read as counting.
	var legacyComment event.BitesCommentCreatedEvent
	if err := json.Unmarshal([]byte(`{"comment_id":"comment-0","post_id":"post-1","post_creator_customer_number":"RC-1","author_customer_number":"RC-2","occurred_at":"2026-12-17T01:02:03Z"}`), &legacyComment); err != nil || legacyComment.CountsForTasks != nil {
		t.Fatalf("legacy comment event must leave counts_for_tasks nil: %+v %v", legacyComment, err)
	}

	assertV5358RoundTrip(t, event.BitesFollowCreatedEvent{
		FollowerCustomerNumber: "RC-2", CreatorCustomerNumber: "RC-1", OccurredAt: at,
	}, "follower_customer_number", "creator_customer_number", "occurred_at")

	assertV5358RoundTrip(t, event.BitesSaveAddedEvent{
		CustomerNumber: "RC-2", PostID: "post-1", CreatorCustomerNumber: "RC-1", OccurredAt: at,
	}, "customer_number", "post_id", "creator_customer_number", "occurred_at")
	assertV5358RoundTrip(t, event.BitesSaveAddedEvent{
		CustomerNumber: "RC-2", RecipeID: "recipe-1", OccurredAt: at,
	}, "customer_number", "recipe_id", "occurred_at")

	assertV5358RoundTrip(t, event.BitesShareOpenedEvent{
		ShareID: "share-1", SharerCustomerNumber: "RC-2", PostID: "post-1", CreatorCustomerNumber: "RC-1",
		OpenCount: 3, TotalOpenCount: 8, OccurredAt: at,
	}, "share_id", "sharer_customer_number", "post_id", "creator_customer_number", "open_count", "total_open_count", "occurred_at")

	assertV5358RoundTrip(t, event.BitesRecipePublishedEvent{
		RecipeID: "recipe-1", SKUCodes: []string{"SKU-1"}, CampaignCodes: []string{"CNY-2027"}, OccurredAt: at,
	}, "recipe_id", "sku_codes", "campaign_codes", "occurred_at")

	for _, status := range []bites_enums.BitesRecipeStatus{
		bites_enums.BitesRecipeStatusPublic, bites_enums.BitesRecipeStatusUnpublished,
	} {
		assertV5358RoundTrip(t, event.BitesRecipeUpdatedEvent{
			RecipeID: "recipe-1", Revision: 4, Status: status, SKUCodes: []string{"SKU-1", "SKU-2"},
			CampaignCodes: []string{"CNY-2027"}, OccurredAt: at,
		}, "recipe_id", "revision", "status", "sku_codes", "campaign_codes", "occurred_at")
	}
	// The ingredient list is always on the wire, so an empty list replaces
	// the one a consumer holds instead of looking like an older emitter.
	assertV5358RoundTrip(t, event.BitesRecipeUpdatedEvent{
		RecipeID: "recipe-1", Revision: 5, Status: bites_enums.BitesRecipeStatusUnpublished, SKUCodes: []string{}, OccurredAt: at,
	}, "recipe_id", "revision", "status", "sku_codes", "occurred_at")

	for _, status := range []bites_enums.BitesPostStatus{
		bites_enums.BitesPostStatusPublic, bites_enums.BitesPostStatusHidden, bites_enums.BitesPostStatusDeleted,
	} {
		assertV5358RoundTrip(t, event.BitesPostStatusChangedEvent{PostID: "post-1", Status: status, OccurredAt: at},
			"post_id", "status", "occurred_at")
	}
	for _, cause := range []bites_enums.BitesPostStatusCause{
		bites_enums.BitesPostStatusCauseCustomerDeletionRequest, bites_enums.BitesPostStatusCauseStaffHidden,
		bites_enums.BitesPostStatusCauseStaffRestored, bites_enums.BitesPostStatusCauseReportsAutoHidden,
		bites_enums.BitesPostStatusCauseProfileHidden, bites_enums.BitesPostStatusCauseProfileShown,
		bites_enums.BitesPostStatusCauseContentCheck,
	} {
		assertV5358RoundTrip(t, event.BitesPostStatusChangedEvent{
			PostID: "post-1", Status: bites_enums.BitesPostStatusHidden, Cause: cause, OccurredAt: at,
		}, "post_id", "status", "cause", "occurred_at")
	}
	for _, reason := range []bites_enums.BitesReportReason{
		bites_enums.BitesReportReasonUnrelatedToFood, bites_enums.BitesReportReasonPrivacyViolation,
		bites_enums.BitesReportReasonCopyrightInfringement, bites_enums.BitesReportReasonAdsOrPromotion,
		bites_enums.BitesReportReasonLowEffortOrInaccurateRecipe, bites_enums.BitesReportReasonOther,
	} {
		assertV5358RoundTrip(t, event.BitesPostStatusChangedEvent{
			PostID: "post-1", Status: bites_enums.BitesPostStatusDeleted,
			Cause: bites_enums.BitesPostStatusCauseStaffViolationTakedown, ViolationReason: reason, OccurredAt: at,
		}, "post_id", "status", "cause", "violation_reason", "occurred_at")
	}
	assertV5358RoundTrip(t, event.BitesPostStatusChangedEvent{
		PostID: "post-1", Status: bites_enums.BitesPostStatusDeleted,
		Cause: bites_enums.BitesPostStatusCauseStaffViolationTakedown, ViolationReason: bites_enums.BitesReportReasonOther,
		CreatorCustomerNumber: "C-1", OccurredAt: at,
	}, "post_id", "status", "cause", "violation_reason", "creator_customer_number", "occurred_at")
	for _, outcome := range []bites_enums.BitesDeletionRequestOutcome{
		bites_enums.BitesDeletionRequestOutcomeApproved, bites_enums.BitesDeletionRequestOutcomeRejected,
	} {
		assertV5358RoundTrip(t, event.BitesDeletionRequestDecidedEvent{
			PostID: "post-1", CreatorCustomerNumber: "C-1", Outcome: outcome, OccurredAt: at,
		}, "post_id", "creator_customer_number", "outcome", "occurred_at")
	}
	// A v53.90 emitter sends no cause; it decodes empty and consumers infer none.
	var legacyStatus event.BitesPostStatusChangedEvent
	if err := json.Unmarshal([]byte(`{"post_id":"post-0","status":"DELETED","occurred_at":"2026-12-17T01:02:03Z"}`), &legacyStatus); err != nil || legacyStatus.Cause != "" || legacyStatus.ViolationReason != "" {
		t.Fatalf("legacy status event must leave cause and reason empty: %+v %v", legacyStatus, err)
	}
	var wireStatus map[string]any
	raw, _ := json.Marshal(event.BitesPostStatusChangedEvent{
		PostID: "post-1", Status: bites_enums.BitesPostStatusDeleted,
		Cause: bites_enums.BitesPostStatusCauseStaffViolationTakedown, ViolationReason: bites_enums.BitesReportReasonAdsOrPromotion, OccurredAt: at,
	})
	if err := json.Unmarshal(raw, &wireStatus); err != nil || wireStatus["cause"] != "staff_violation_takedown" || wireStatus["violation_reason"] != "ads_or_promotion" {
		t.Fatalf("takedown wire values changed: %s %v", raw, err)
	}
}

// TestBitesEventsCarryNoFreeTextOrContactFields keeps customer-written text,
// names and contact details out of every Bites payload.
func TestBitesEventsCarryNoFreeTextOrContactFields(t *testing.T) {
	forbidden := []string{"text", "caption", "comment_body", "nickname", "name", "email", "phone", "url", "avatar"}
	for _, model := range []any{
		event.BitesPostPublishedEvent{}, event.BitesCommentCreatedEvent{}, event.BitesFollowCreatedEvent{},
		event.BitesSaveAddedEvent{}, event.BitesShareOpenedEvent{}, event.BitesRecipePublishedEvent{},
		event.BitesPostStatusChangedEvent{}, event.BitesRecipeUpdatedEvent{},
		event.BitesDeletionRequestDecidedEvent{},
	} {
		modelType := reflect.TypeOf(model)
		for index := 0; index < modelType.NumField(); index++ {
			key, _, _ := strings.Cut(modelType.Field(index).Tag.Get("json"), ",")
			for _, fragment := range forbidden {
				if strings.Contains(key, fragment) {
					t.Errorf("%s.%s must not be on bites-events", modelType.Name(), key)
				}
			}
		}
		if _, err := json.Marshal(model); err != nil {
			t.Errorf("marshal empty %s: %v", modelType.Name(), err)
		}
	}
}
