package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"

// EmailTextLink is the destination of one link marker. ID matches the n of a
// [words]{n} marker in the block's text (1..60, unique within the block's
// Links). The target is not translatable.
type EmailTextLink struct {
	ID     int             `json:"id"`
	Target link.LinkTarget `json:"target"`
}
