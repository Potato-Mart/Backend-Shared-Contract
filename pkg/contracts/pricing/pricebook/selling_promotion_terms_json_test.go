package pricebook

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/pricebook/pricebook_enums"
)

func TestSellingPromotionTermsOmitAbsentFields(t *testing.T) {
	assertSellingJSON(t, SellingPromotionTerms{}, `{}`)
	assertSellingJSON(t, SellingPromotionGiftTerms{}, `{}`)
	assertSellingJSON(t, SellingPromotionTierTerms{}, `{"minimum_base_units":0}`)
	assertSellingJSON(t, SellingPromotionDisplay{Kind: "bogo"},
		`{"kind":"bogo","conditional":false,"applied_to_effective_price":false}`)
}

func TestSellingPromotionTermsKeepZeroValuesOnPointers(t *testing.T) {
	zero := int64(0)
	assertSellingJSON(t, SellingPromotionTerms{DiscountBasisPoints: &zero, AddonPackagePrice: &money.Money{Currency: "AUD"}},
		`{"addon_package_price":{"amount_minor":0,"currency":"AUD"},"discount_basis_points":0}`)
	assertSellingJSON(t, SellingPromotionGiftTerms{GiftBaseUnits: &zero, MinimumOrderAmount: &money.Money{Currency: "AUD"}},
		`{"gift_base_units":0,"minimum_order_amount":{"amount_minor":0,"currency":"AUD"}}`)
}

func TestSellingPromotionTermsCarryBuyOneGetOne(t *testing.T) {
	qualifier, gift, perAward := int64(1), int64(1), int64(2)
	assertSellingJSON(t, SellingPromotionDisplay{Kind: "bogo", Conditional: true, Terms: &SellingPromotionTerms{QualifierBaseUnits: &qualifier, GiftBaseUnits: &gift, BaseUnitsPerAward: &perAward}},
		`{"kind":"bogo","conditional":true,"applied_to_effective_price":false,"terms":{"qualifier_base_units":1,"gift_base_units":1,"base_units_per_award":2}}`)
}

func TestSellingPromotionTermsRoundTripEveryField(t *testing.T) {
	number := func(value int64) *int64 { return &value }
	amount := func(minor int64) *money.Money { return &money.Money{AmountMinor: minor, Currency: "AUD"} }
	value := SellingPromotionDisplay{
		Kind: "spend_gift",
		Terms: &SellingPromotionTerms{
			QualifierBaseUnits:             number(2),
			GiftBaseUnits:                  number(1),
			BaseUnitsPerAward:              number(3),
			MinimumOrderAmount:             amount(5000),
			AddonPackagePrice:              amount(100),
			BundlePackagePrice:             amount(900),
			DiscountBasisPoints:            number(1000),
			DiscountAmount:                 amount(200),
			FixedPackagePrice:              amount(700),
			MaximumApplicationsPerCustomer: number(4),
			GroupPackageCount:              number(6),
			GiftTiers: []SellingPromotionGiftTerms{
				{GiftBaseUnits: number(1), MinimumOrderAmount: amount(5000)},
				{QualifierBaseUnits: number(3), GiftBaseUnits: number(2), MinimumOrderAmount: amount(10000)},
			},
			PromotionUnits:      number(2),
			PromotionTotalPrice: amount(2800),
			Tiers: []SellingPromotionTierTerms{
				{MinimumBaseUnits: 2, DiscountBasisPoints: number(1000), PromotionTotalPrice: amount(1980)},
				{MinimumBaseUnits: 3, UnitPrice: amount(900), PromotionTotalPrice: amount(2700)},
				{MinimumBaseUnits: 6, TotalPrice: amount(4800)},
			},
			TierMixAllowed: true,
			GroupMode:      pricebook_enums.SellingPromotionGroupModeSameProduct,
		},
	}
	payload := assertSellingJSON(t, value, `{
		"kind":"spend_gift","conditional":false,"applied_to_effective_price":false,
		"terms":{
			"qualifier_base_units":2,"gift_base_units":1,"base_units_per_award":3,
			"minimum_order_amount":{"amount_minor":5000,"currency":"AUD"},
			"addon_package_price":{"amount_minor":100,"currency":"AUD"},
			"bundle_package_price":{"amount_minor":900,"currency":"AUD"},
			"discount_basis_points":1000,
			"discount_amount":{"amount_minor":200,"currency":"AUD"},
			"fixed_package_price":{"amount_minor":700,"currency":"AUD"},
			"maximum_applications_per_customer":4,
			"group_package_count":6,
			"gift_tiers":[
				{"gift_base_units":1,"minimum_order_amount":{"amount_minor":5000,"currency":"AUD"}},
				{"qualifier_base_units":3,"gift_base_units":2,"minimum_order_amount":{"amount_minor":10000,"currency":"AUD"}}
			],
			"promotion_units":2,
			"promotion_total_price":{"amount_minor":2800,"currency":"AUD"},
			"tiers":[
				{"minimum_base_units":2,"discount_basis_points":1000,"promotion_total_price":{"amount_minor":1980,"currency":"AUD"}},
				{"minimum_base_units":3,"unit_price":{"amount_minor":900,"currency":"AUD"},"promotion_total_price":{"amount_minor":2700,"currency":"AUD"}},
				{"minimum_base_units":6,"total_price":{"amount_minor":4800,"currency":"AUD"}}
			],
			"tier_mix_allowed":true,
			"group_mode":"same_product"
		}
	}`)
	var decoded SellingPromotionDisplay
	if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(value, decoded) {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
}

func TestSellingPromotionTermsCarryNoExecutableRuleFields(t *testing.T) {
	number := func(value int64) *int64 { return &value }
	amount := &money.Money{AmountMinor: 1, Currency: "AUD"}
	payload, err := json.Marshal(SellingPromotionTerms{
		QualifierBaseUnits: number(1), GiftBaseUnits: number(1), BaseUnitsPerAward: number(2),
		MinimumOrderAmount: amount, AddonPackagePrice: amount, BundlePackagePrice: amount,
		DiscountBasisPoints: number(1), DiscountAmount: amount, FixedPackagePrice: amount,
		MaximumApplicationsPerCustomer: number(1), GroupPackageCount: number(1),
		GiftTiers:      []SellingPromotionGiftTerms{{GiftBaseUnits: number(1)}},
		PromotionUnits: number(1), PromotionTotalPrice: amount,
		Tiers:          []SellingPromotionTierTerms{{MinimumBaseUnits: 2, DiscountBasisPoints: number(1)}},
		TierMixAllowed: true,
		GroupMode:      pricebook_enums.SellingPromotionGroupModeMixed,
	})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 17 {
		t.Fatalf("terms expose %d fields, want the 17 reviewed ones: %s", len(decoded), payload)
	}
	for _, forbidden := range []string{"rule_id", "rule_ids", "priority", "stacking", "stackable", "usage_count"} {
		if _, found := decoded[forbidden]; found {
			t.Fatalf("terms expose %s", forbidden)
		}
	}
	var tiers []map[string]json.RawMessage
	if err := json.Unmarshal(decoded["tiers"], &tiers); err != nil || len(tiers) != 1 {
		t.Fatalf("tiers: %s %v", decoded["tiers"], err)
	}
	for _, forbidden := range []string{"rule_id", "priority", "stacking", "mix_allowed"} {
		if _, found := tiers[0][forbidden]; found {
			t.Fatalf("tier terms expose %s", forbidden)
		}
	}
}

func TestSellingPromotionTermsCarryPromotionUnitsAndTotal(t *testing.T) {
	units := int64(2)
	assertSellingJSON(t, SellingPromotionDisplay{Kind: "bundle", Conditional: true, Terms: &SellingPromotionTerms{
		PromotionUnits:      &units,
		PromotionTotalPrice: &money.Money{AmountMinor: 2800, Currency: "AUD"},
	}}, `{"kind":"bundle","conditional":true,"applied_to_effective_price":false,"terms":{"promotion_units":2,"promotion_total_price":{"amount_minor":2800,"currency":"AUD"}}}`)
}

// A 2 @ 10% off / 3 @ 15% off ladder on an $11 product: the first tier still
// fills promotion_units and promotion_total_price, and every tier carries its
// own checkout total. The mix flag is omitted when each product counts alone.
func TestSellingPromotionTermsCarryTierLadder(t *testing.T) {
	units := int64(2)
	tenPercent, fifteenPercent := int64(1000), int64(1500)
	ladder := func(mix bool) SellingPromotionDisplay {
		return SellingPromotionDisplay{Kind: "tiered_pricing", Conditional: true, Terms: &SellingPromotionTerms{
			PromotionUnits:      &units,
			PromotionTotalPrice: &money.Money{AmountMinor: 1980, Currency: "AUD"},
			Tiers: []SellingPromotionTierTerms{
				{MinimumBaseUnits: 2, DiscountBasisPoints: &tenPercent, PromotionTotalPrice: &money.Money{AmountMinor: 1980, Currency: "AUD"}},
				{MinimumBaseUnits: 3, DiscountBasisPoints: &fifteenPercent, PromotionTotalPrice: &money.Money{AmountMinor: 2805, Currency: "AUD"}},
			},
			TierMixAllowed: mix,
		}}
	}
	const prefix = `{"kind":"tiered_pricing","conditional":true,"applied_to_effective_price":false,"terms":{` +
		`"promotion_units":2,"promotion_total_price":{"amount_minor":1980,"currency":"AUD"},`
	const tiers = `"tiers":[` +
		`{"minimum_base_units":2,"discount_basis_points":1000,"promotion_total_price":{"amount_minor":1980,"currency":"AUD"}},` +
		`{"minimum_base_units":3,"discount_basis_points":1500,"promotion_total_price":{"amount_minor":2805,"currency":"AUD"}}]`
	assertSellingJSON(t, ladder(true), prefix+tiers+`,"tier_mix_allowed":true}}`)
	assertSellingJSON(t, ladder(false), prefix+tiers+`}}`)
}

// A quantity deal states how it groups units; a publisher that has not filled
// the mode yet omits it, which consumers read as today's mixed wording.
func TestSellingPromotionTermsCarryQuantityGroupMode(t *testing.T) {
	units, tenPercent := int64(4), int64(1000)
	deal := func(mode pricebook_enums.SellingPromotionGroupMode) SellingPromotionDisplay {
		return SellingPromotionDisplay{Kind: "quantity_discount", Conditional: true, Terms: &SellingPromotionTerms{
			DiscountBasisPoints: &tenPercent,
			PromotionUnits:      &units,
			GroupMode:           mode,
		}}
	}
	const prefix = `{"kind":"quantity_discount","conditional":true,"applied_to_effective_price":false,"terms":{` +
		`"discount_basis_points":1000,"promotion_units":4`
	assertSellingJSON(t, deal(pricebook_enums.SellingPromotionGroupModeSameProduct), prefix+`,"group_mode":"same_product"}}`)
	assertSellingJSON(t, deal(pricebook_enums.SellingPromotionGroupModeMixed), prefix+`,"group_mode":"mixed"}}`)
	assertSellingJSON(t, deal(""), prefix+`}}`)
}
