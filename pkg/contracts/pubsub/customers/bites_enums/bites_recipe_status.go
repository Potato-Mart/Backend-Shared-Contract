package bites_enums

// BitesRecipeStatus is whether a staff-written Bites recipe is shown to
// customers.
type BitesRecipeStatus string

const (
	// BitesRecipeStatusPublic means the recipe is shown to everyone.
	BitesRecipeStatusPublic BitesRecipeStatus = "PUBLIC"
	// BitesRecipeStatusUnpublished means staff took the recipe back; it may
	// become public again later.
	BitesRecipeStatusUnpublished BitesRecipeStatus = "UNPUBLISHED"
)

// IsValid reports whether s is a known BitesRecipeStatus.
func (s BitesRecipeStatus) IsValid() bool {
	switch s {
	case BitesRecipeStatusPublic, BitesRecipeStatusUnpublished:
		return true
	}
	return false
}

// String returns the wire value for s.
func (s BitesRecipeStatus) String() string { return string(s) }
