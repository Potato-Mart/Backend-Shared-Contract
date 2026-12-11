package template

// EmailTextMark is the text style of the words one [words]{n} marker of a
// block's text selects. ID matches the n of the marker (1..60, unique within
// the block's TextMarks). The same ID may also name an entry in Links, which
// makes the styled words a link.
type EmailTextMark struct {
	ID    int            `json:"id"`
	Style EmailTextStyle `json:"style"`
}
