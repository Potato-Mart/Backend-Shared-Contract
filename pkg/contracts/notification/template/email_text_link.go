package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"

// EmailTextLink is the destination of one paragraph link marker. ID matches
// the n of a [words]{n} marker in the paragraph text (1..20, unique within the
// block). The target is not translatable.
type EmailTextLink struct {
	ID     int             `json:"id"`
	Target link.LinkTarget `json:"target"`
}
