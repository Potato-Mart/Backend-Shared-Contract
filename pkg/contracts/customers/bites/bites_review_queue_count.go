package bites

// BitesReviewQueueCount is how many Bites items wait for a staff decision:
// exactly the items the moderation queue lists when no state is asked for.
// Flagged items were stopped by the content check, reported items were hidden
// after reports; posts, comments and every profile part are counted alike.
// Total is Flagged plus Reported.
type BitesReviewQueueCount struct {
	Total    int64 `json:"total"`
	Flagged  int64 `json:"flagged"`
	Reported int64 `json:"reported"`
}
