package shipping

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
)

func rateCostFixture() Rate {
	at := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	return Rate{
		ID:          "rate_1",
		ZoneID:      "zone_1",
		Name:        "standard",
		Price:       money.Money{AmountMinor: 995, Currency: "AUD"},
		IsActive:    true,
		AuditFields: audit.AuditFields{CreatedAt: at, UpdatedAt: at},
	}
}

// A rate without a cost keeps the exact wire bytes it had before cost existed.
func TestRateWithoutCostMarshalsUnchanged(t *testing.T) {
	payload, err := json.Marshal(rateCostFixture())
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"id":"rate_1","zone_id":"zone_1","name":"standard","price":{"amount_minor":995,"currency":"AUD"},"is_active":true,` +
		`"created_at":"2026-12-10T00:00:00Z","updated_at":"2026-12-10T00:00:00Z"}`
	if string(payload) != want {
		t.Fatalf("rate without cost:\n got %s\nwant %s", payload, want)
	}
}

// Wire shape only, matching Orders' staff rate read: Orders owns validation
// and the cost calculation.
func TestRateCostRoundTrip(t *testing.T) {
	rate := rateCostFixture()
	rate.Cost = &RateCost{
		Delivery: &RateDeliveryCost{
			BaseFee:       money.Money{AmountMinor: 1250, Currency: "AUD"},
			IncludedBoxes: 2,
			ExtraBoxFee:   money.Money{AmountMinor: 300, Currency: "AUD"},
		},
		Transfer: &RateTransferCost{
			PerBoxFee:           money.Money{AmountMinor: 180, Currency: "AUD"},
			FuelLevyBasisPoints: 1500,
		},
	}
	payload, err := json.Marshal(rate)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"id":"rate_1","zone_id":"zone_1","name":"standard","price":{"amount_minor":995,"currency":"AUD"},"is_active":true,` +
		`"cost":{"delivery":{"base_fee":{"amount_minor":1250,"currency":"AUD"},"included_boxes":2,"extra_box_fee":{"amount_minor":300,"currency":"AUD"}},` +
		`"transfer":{"per_box_fee":{"amount_minor":180,"currency":"AUD"},"fuel_levy_basis_points":1500}},` +
		`"created_at":"2026-12-10T00:00:00Z","updated_at":"2026-12-10T00:00:00Z"}`
	if string(payload) != want {
		t.Fatalf("rate with cost:\n got %s\nwant %s", payload, want)
	}
	var decoded Rate
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.Cost, rate.Cost) {
		t.Fatalf("cost round trip changed: %+v", decoded.Cost)
	}

	payload, err = json.Marshal(RateCost{Transfer: rate.Cost.Transfer})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(payload); got != `{"transfer":{"per_box_fee":{"amount_minor":180,"currency":"AUD"},"fuel_levy_basis_points":1500}}` {
		t.Fatalf("transfer-only cost: %s", got)
	}
}
