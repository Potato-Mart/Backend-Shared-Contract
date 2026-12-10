package pricebook_enums

// SellingPromotionGroupMode says how a quantity deal counts units toward its
// required quantity: mixed pools the units of every product the deal names,
// same_product counts each product on its own.
type SellingPromotionGroupMode string

const (
	SellingPromotionGroupModeMixed       SellingPromotionGroupMode = "mixed"
	SellingPromotionGroupModeSameProduct SellingPromotionGroupMode = "same_product"
)

func (v SellingPromotionGroupMode) IsValid() bool {
	return v == SellingPromotionGroupModeMixed || v == SellingPromotionGroupModeSameProduct
}

func (v SellingPromotionGroupMode) String() string { return string(v) }
