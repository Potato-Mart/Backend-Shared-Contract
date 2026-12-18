package campaign

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link"
)

// CampaignCallToAction is the optional button on a campaign's own page. Label
// is the button text, one entry per language; Target is where the button goes.
// It uses the same LinkTarget as Notification's customer-message links, so the
// web and the apps resolve one target format everywhere.
type CampaignCallToAction struct {
	Label  []localization.LocalizedName `json:"label"`
	Target link.LinkTarget              `json:"target"`
}
