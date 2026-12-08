package ads

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/ads/ads_enums"

// AdDraftPlatformObject is one object a draft submission created on the
// platform, and what became of it.
//
// A submission that creates a new campaign and ad set builds several objects
// in order. When a later step fails, the ones already built are removed again;
// one that cannot be removed is left paused. Every object is listed with its
// outcome either way, so an operator can see exactly what exists on the
// platform without opening Ads Manager. ID is the platform's own opaque
// identifier.
type AdDraftPlatformObject struct {
	Kind    ads_enums.AdPlatformObjectKind    `json:"kind,omitempty"`
	ID      string                            `json:"id,omitempty"`
	Outcome ads_enums.AdPlatformObjectOutcome `json:"outcome,omitempty"`
}
