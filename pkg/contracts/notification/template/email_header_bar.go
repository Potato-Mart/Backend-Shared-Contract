package template

// EmailHeaderBar is the payload of a header_bar email block: text, links and
// buttons in the order of Items (at most 8), side by side on one line until an
// item starts a new one. Gap is the space between two items in pixels, 0 to
// 64; an absent gap means 24. An unfinished email may hold no items; an email
// that is sent has at least one.
type EmailHeaderBar struct {
	Items []EmailHeaderItem `json:"items"`
	Gap   *int              `json:"gap,omitempty"`
}
