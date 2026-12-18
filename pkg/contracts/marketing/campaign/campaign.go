package campaign

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/geography"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/marketing/campaign/campaign_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
	"time"
)

// Campaign permits incomplete authored drafts. Customers owns publication and
// effective-state evaluation; Pricing owns commercial decisions.
type Campaign struct {
	ID           string                       `json:"id,omitempty"`
	CampaignCode string                       `json:"campaign_code"`
	MarketCode   string                       `json:"market_code,omitempty"`
	CountryCode  geography.CountryCode        `json:"country_code,omitempty"`
	CurrencyCode string                       `json:"currency_code,omitempty"`
	Title        []localization.LocalizedName `json:"title,omitempty"`
	Description  []localization.LocalizedText `json:"description,omitempty"`
	Media        *security.ObjectMedia        `json:"media,omitempty"`
	// CardMedia is the campaign's 9:16 portrait artwork for the apps' Home
	// campaign cards. It is optional and campaign-level, not a placement; apps
	// fall back to Media (the 16:9 cover) when it is absent.
	CardMedia *security.ObjectMedia `json:"card_media,omitempty"`
	// CoverTarget is where a tap on the campaign's cover artwork (Media, and
	// CardMedia in the apps) goes. CallToAction is the optional button on the
	// campaign's own page. Both are optional: nil keeps today's behaviour, a
	// tap opening the campaign page. Customers checks the target's shape when
	// the campaign is saved and leaves out of its storefront reads a target
	// that has stopped working (an archived or ended campaign, an ended
	// promotion or coupon, a product no longer sold), so readers then also
	// open the campaign page. Web targets are https only and limited to the
	// hosts Customers allows. The POS customer display never receives them.
	CoverTarget        *link.LinkTarget                      `json:"cover_target,omitempty"`
	CallToAction       *CampaignCallToAction                 `json:"call_to_action,omitempty"`
	Placements         []Placement                           `json:"placements"`
	Offers             []OfferLink                           `json:"offers"`
	Published          bool                                  `json:"published"`
	StartsAt           *time.Time                            `json:"starts_at,omitempty"`
	EndsAt             *time.Time                            `json:"ends_at,omitempty"`
	ScheduleTimezone   string                                `json:"schedule_timezone,omitempty"`
	Audience           []campaign_enums.CampaignCustomerType `json:"audience"`
	GeographicScope    geography.GeographicScope             `json:"geographic_scope,omitempty"`
	Targets            CampaignTarget                        `json:"targets,omitempty"`
	Status             campaign_enums.CampaignStatus         `json:"publication_status"`
	EffectiveStatus    string                                `json:"effective_status"`
	Revision           int64                                 `json:"revision"`
	ActivationRevision int64                                 `json:"publication_revision"`
	ActivatedAt        *time.Time                            `json:"published_at,omitempty"`
	DeactivatedAt      *time.Time                            `json:"paused_at,omitempty"`
	ArchivedAt         *time.Time                            `json:"archived_at,omitempty"`
	audit.AuditFields
}
