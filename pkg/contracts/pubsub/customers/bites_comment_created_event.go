package customers

import "time"

// BitesCommentCreatedEvent is emitted on the bites-events topic
// (bites.comment_created) when a comment or a reply on a Bites post becomes
// visible. AggregateID is the post ID and CommentID is the dedupe key.
//
// A reply has ParentCommentID and ParentAuthorCustomerNumber set; the parent
// comment's author is the person to notify. A consumer skips a notification
// when AuthorCustomerNumber is also the recipient. The event never carries the
// comment text, a nickname or contact details.
type BitesCommentCreatedEvent struct {
	CommentID                  string    `json:"comment_id"`
	PostID                     string    `json:"post_id"`
	PostCreatorCustomerNumber  string    `json:"post_creator_customer_number"`
	AuthorCustomerNumber       string    `json:"author_customer_number"`
	ParentCommentID            string    `json:"parent_comment_id,omitempty"`
	ParentAuthorCustomerNumber string    `json:"parent_author_customer_number,omitempty"`
	OccurredAt                 time.Time `json:"occurred_at"`
}
