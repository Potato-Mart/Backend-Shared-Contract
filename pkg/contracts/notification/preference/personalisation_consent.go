package preference

import (
	"time"
)

// PersonalisationConsent is the latest personalisation consent held by the
// preference aggregate: whether the customer allows recommendations built from
// their own order history. Granted false is an explicit refusal. The owning
// service stamps PolicyVersion, Source and ChangedAt.
type PersonalisationConsent struct {
	Granted       bool      `json:"granted"`
	PolicyVersion string    `json:"policy_version,omitempty"`
	Source        string    `json:"source,omitempty"`
	ChangedAt     time.Time `json:"changed_at"`
}
