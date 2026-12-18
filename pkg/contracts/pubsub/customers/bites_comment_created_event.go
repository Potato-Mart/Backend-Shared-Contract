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
//
// CountsForTasks is computed by Customers when the comment is saved: true when
// the comment text, trimmed of surrounding whitespace, has 5 or more Unicode
// characters (runes) and is not made only of emoji, punctuation or whitespace;
// false otherwise. Nil means an older emitter; consumers treat nil as counting,
// which is how every comment counted before the field existed.
type BitesCommentCreatedEvent struct {
	CommentID                  string    `json:"comment_id"`
	PostID                     string    `json:"post_id"`
	PostCreatorCustomerNumber  string    `json:"post_creator_customer_number"`
	AuthorCustomerNumber       string    `json:"author_customer_number"`
	ParentCommentID            string    `json:"parent_comment_id,omitempty"`
	ParentAuthorCustomerNumber string    `json:"parent_author_customer_number,omitempty"`
	CountsForTasks             *bool     `json:"counts_for_tasks,omitempty"`
	OccurredAt                 time.Time `json:"occurred_at"`
}
