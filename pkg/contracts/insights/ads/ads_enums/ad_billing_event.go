package ads_enums

// AdBillingEvent is what a new Meta ad set is charged for.
type AdBillingEvent string

const (
	// AdBillingEventImpressions charges per impression.
	AdBillingEventImpressions AdBillingEvent = "impressions"
	// AdBillingEventLinkClicks charges per link click.
	AdBillingEventLinkClicks AdBillingEvent = "link_clicks"
)

// IsValid reports whether e is a known AdBillingEvent.
func (e AdBillingEvent) IsValid() bool {
	switch e {
	case AdBillingEventImpressions, AdBillingEventLinkClicks:
		return true
	}
	return false
}

func (e AdBillingEvent) String() string { return string(e) }
