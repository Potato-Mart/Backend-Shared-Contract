package link_enums

// LinkTargetKind identifies what a notification link target points at.
type LinkTargetKind string

const (
	LinkTargetKindCampaign  LinkTargetKind = "campaign"
	LinkTargetKindPromotion LinkTargetKind = "promotion"
	LinkTargetKindCoupon    LinkTargetKind = "coupon"
	LinkTargetKindBrand     LinkTargetKind = "brand"
	LinkTargetKindProduct   LinkTargetKind = "product"
	LinkTargetKindSelection LinkTargetKind = "selection"
	LinkTargetKindPage      LinkTargetKind = "page"
	LinkTargetKindWeb       LinkTargetKind = "web"
)

// IsValid reports whether the value is a supported LinkTargetKind.
func (v LinkTargetKind) IsValid() bool {
	switch v {
	case LinkTargetKindCampaign, LinkTargetKindPromotion, LinkTargetKindCoupon, LinkTargetKindBrand,
		LinkTargetKindProduct, LinkTargetKindSelection, LinkTargetKindPage, LinkTargetKindWeb:
		return true
	}
	return false
}

// String returns the wire value.
func (v LinkTargetKind) String() string { return string(v) }
