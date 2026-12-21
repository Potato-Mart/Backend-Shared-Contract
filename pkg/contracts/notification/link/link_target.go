package link

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/link/link_enums"

// LinkTarget is a typed destination for a push notification, an in-app inbox
// item, or an email link, button or image. Kind decides which other fields
// apply; every field a kind does not list stays empty:
//
//   - campaign: Ref is the storefront campaign code.
//   - promotion: Ref is the Pricing promotion id.
//   - coupon: Ref is the Pricing coupon id. Opening the link claims the coupon
//     for the signed-in customer, after sign-in when needed.
//   - brand: Ref is the brand slug.
//   - product: Ref is the product SKU code.
//   - selection: Ref is the product selection slug.
//   - page: PageCode names the storefront page. Ref is the category key when
//     PageCode is category and is empty for every other page.
//   - web: URL is an absolute https URL. Web targets are valid in email, push
//     notifications and in-app inbox items (since v53.94.0; push rejected
//     them before). Campaign click targets (marketing/campaign) also accept
//     them, limited to the hosts Customers allows.
//
// Refs are trimmed, case-sensitive canonical keys. A target carries no locale:
// the same target is used by every language variant and each client adds its
// own locale when it resolves the route.
type LinkTarget struct {
	Kind     link_enums.LinkTargetKind `json:"kind"`
	Ref      string                    `json:"ref,omitempty"`
	PageCode link_enums.LinkPageCode   `json:"page_code,omitempty"`
	URL      string                    `json:"url,omitempty"`
}
