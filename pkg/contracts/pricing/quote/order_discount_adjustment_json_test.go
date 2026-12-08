package quote

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/quote/quote_enums"
)

func TestOrderDiscountAdjustmentJSONRoundTripsSignedValues(t *testing.T) {
	basisPoints := int64(-1000)
	adjustment := OrderDiscountAdjustment{
		ID:                 "amendment_2",
		Mode:               quote_enums.ManualDiscountModePercent,
		PercentBasisPoints: &basisPoints,
		BaseTotal:          money.Money{AmountMinor: 8000, Currency: "AUD"},
		AppliedAmount:      money.Money{AmountMinor: -800, Currency: "AUD"},
		AppliedTax:         money.Money{AmountMinor: -73, Currency: "AUD"},
		ReasonCode:         "correction",
		Reason:             "Took off too much on the first edit",
		ActorUserID:        "staff_1",
		AppliedAt:          time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC),
	}
	payload, err := json.Marshal(adjustment)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"amendment_2","mode":"percent","percent_basis_points":-1000,"base_total":{"amount_minor":8000,"currency":"AUD"},"applied_amount":{"amount_minor":-800,"currency":"AUD"},"applied_tax":{"amount_minor":-73,"currency":"AUD"},"reason_code":"correction","reason":"Took off too much on the first edit","actor_user_id":"staff_1","applied_at":"2026-12-08T01:02:03Z"}`
	if string(payload) != want {
		t.Fatalf("adjustment JSON = %s, want %s", payload, want)
	}
	var decoded OrderDiscountAdjustment
	if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(adjustment, decoded) {
		t.Fatalf("adjustment round trip: %+v %v", decoded, err)
	}
}

func TestOrderDiscountAdjustmentCarriesOnlyTheRequestedValueForItsMode(t *testing.T) {
	amount := money.Money{AmountMinor: -2000, Currency: "AUD"}
	target := money.Money{AmountMinor: 80000, Currency: "AUD"}
	for _, tc := range []struct {
		mode    quote_enums.ManualDiscountMode
		set     func(*OrderDiscountAdjustment)
		present string
		absent  []string
	}{
		{quote_enums.ManualDiscountModeAmount, func(a *OrderDiscountAdjustment) { a.RequestedAmount = &amount }, `"requested_amount":{"amount_minor":-2000,"currency":"AUD"}`, []string{"percent_basis_points", "target_total"}},
		{quote_enums.ManualDiscountModeSetTotal, func(a *OrderDiscountAdjustment) { a.TargetTotal = &target }, `"target_total":{"amount_minor":80000,"currency":"AUD"}`, []string{"percent_basis_points", "requested_amount"}},
	} {
		t.Run(string(tc.mode), func(t *testing.T) {
			adjustment := OrderDiscountAdjustment{
				ID:            "amendment_1",
				Mode:          tc.mode,
				BaseTotal:     money.Money{AmountMinor: 90000, Currency: "AUD"},
				AppliedAmount: money.Money{AmountMinor: 10000, Currency: "AUD"},
				AppliedTax:    money.Money{AmountMinor: 909, Currency: "AUD"},
				AppliedAt:     time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC),
			}
			tc.set(&adjustment)
			payload, err := json.Marshal(adjustment)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(payload), `"mode":"`+string(tc.mode)+`"`) || !strings.Contains(string(payload), tc.present) {
				t.Fatalf("adjustment JSON = %s, want mode %s and %s", payload, tc.mode, tc.present)
			}
			for _, key := range append(tc.absent, "reason_code", "reason", "actor_user_id", "legacy") {
				if strings.Contains(string(payload), `"`+key+`":`) {
					t.Fatalf("adjustment JSON unexpectedly includes %s: %s", key, payload)
				}
			}
			var decoded OrderDiscountAdjustment
			if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(adjustment, decoded) {
				t.Fatalf("adjustment round trip: %+v %v", decoded, err)
			}
		})
	}
}

func TestOrderDiscountAdjustmentMarksLegacyConversions(t *testing.T) {
	amount := money.Money{AmountMinor: 500, Currency: "AUD"}
	adjustment := OrderDiscountAdjustment{
		ID:              "amendment_legacy",
		Mode:            quote_enums.ManualDiscountModeAmount,
		RequestedAmount: &amount,
		BaseTotal:       money.Money{AmountMinor: 4500, Currency: "AUD"},
		AppliedAmount:   amount,
		AppliedTax:      money.Money{AmountMinor: 45, Currency: "AUD"},
		AppliedAt:       time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC),
		Legacy:          true,
	}
	payload, err := json.Marshal(adjustment)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(payload), `"applied_at":"2026-11-20T00:00:00Z","legacy":true}`) {
		t.Fatalf("legacy adjustment JSON = %s", payload)
	}
	var decoded OrderDiscountAdjustment
	if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(adjustment, decoded) {
		t.Fatalf("legacy adjustment round trip: %+v %v", decoded, err)
	}
}

func TestPriceSnapshotCarriesSignedDiscountAdjustmentAllocations(t *testing.T) {
	snapshot := PriceSnapshot{QuoteID: "quote_1", LineID: "line_1", DiscountAdjustments: []DiscountAdjustmentLineAllocation{
		{AdjustmentID: "amendment_1", AllocatedGross: money.Money{AmountMinor: 300, Currency: "AUD"}, AllocatedTax: money.Money{AmountMinor: 27, Currency: "AUD"}},
		{AdjustmentID: "amendment_2", AllocatedGross: money.Money{AmountMinor: -100, Currency: "AUD"}, AllocatedTax: money.Money{AmountMinor: -9, Currency: "AUD"}},
	}}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	want := `"discount_adjustments":[{"adjustment_id":"amendment_1","allocated_gross":{"amount_minor":300,"currency":"AUD"},"allocated_tax":{"amount_minor":27,"currency":"AUD"}},{"adjustment_id":"amendment_2","allocated_gross":{"amount_minor":-100,"currency":"AUD"},"allocated_tax":{"amount_minor":-9,"currency":"AUD"}}]`
	if !strings.Contains(string(payload), want) {
		t.Fatalf("PriceSnapshot JSON = %s, want %s", payload, want)
	}
	var decoded PriceSnapshot
	if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(snapshot, decoded) {
		t.Fatalf("discount adjustment allocation round trip: %+v %v", decoded.DiscountAdjustments, err)
	}
}

func TestPriceSnapshotOmitsAbsentDiscountAdjustments(t *testing.T) {
	for _, snapshot := range []PriceSnapshot{{}, {DiscountAdjustments: []DiscountAdjustmentLineAllocation{}}} {
		payload, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(payload), `"discount_adjustments"`) {
			t.Fatalf("empty discount adjustments must be omitted: %s", payload)
		}
	}
}
