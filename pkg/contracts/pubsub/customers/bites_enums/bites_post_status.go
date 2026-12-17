package bites_enums

// BitesPostStatus is whether a published Bites post may be shown.
type BitesPostStatus string

const (
	// BitesPostStatusPublic means a hidden post is shown again.
	BitesPostStatusPublic BitesPostStatus = "PUBLIC"
	// BitesPostStatusHidden means the post may not be shown for now.
	BitesPostStatusHidden BitesPostStatus = "HIDDEN"
	// BitesPostStatusDeleted means the post is gone. It is final.
	BitesPostStatusDeleted BitesPostStatus = "DELETED"
)

// IsValid reports whether s is a known BitesPostStatus.
func (s BitesPostStatus) IsValid() bool {
	switch s {
	case BitesPostStatusPublic, BitesPostStatusHidden, BitesPostStatusDeleted:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s BitesPostStatus) String() string { return string(s) }
