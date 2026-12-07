package rankings

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/product"
)

func roundTrip[T any](t *testing.T, value T, fields ...string) T {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %T: %v", value, err)
	}
	for _, field := range fields {
		if !strings.Contains(string(payload), field) {
			t.Fatalf("%T JSON missing %s: %s", value, field, payload)
		}
	}
	var decoded T
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal %T: %v", value, err)
	}
	if !reflect.DeepEqual(decoded, value) {
		t.Fatalf("%T did not round-trip:\n got %+v\nwant %+v", value, decoded, value)
	}
	return decoded
}

func TestRankingListJSONShape(t *testing.T) {
	asOf := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	list := RankingList{
		Generation: "orders-1", CatalogueGeneration: "catalogue-1", PricingGeneration: "pricing-1", RankingGeneration: "ranking-1",
		AsOf: asOf, Timezone: "Australia/Melbourne", MarketCode: "AU-VIC", Total: 2, Page: 1, PageSize: 20,
		Items: []RankingRow{
			{SKUCode: "SKU1", MarketCode: "AU-VIC", Rank: 1, SalesPerformance: &product.SalesPerformanceStats{
				Last7Days:     product.SalesWindowStats{WindowDays: 7, SalesTotals: product.SalesTotals{NetUnits: 9}},
				CategoryRanks: []product.CategorySalesRank{{CategoryTagCode: "drinks", Rank: 1, Population: 4, WindowDays: 7, NetUnits: 9}},
				AsOf:          asOf, Timezone: "Australia/Melbourne",
			}},
			{SKUCode: "SKU2", MarketCode: "AU-VIC", Rank: 2},
		},
	}
	roundTrip(t, list,
		`"generation":"orders-1"`, `"catalogue_generation":"catalogue-1"`, `"pricing_generation":"pricing-1"`,
		`"ranking_generation":"ranking-1"`, `"as_of":"2026-12-07T01:00:00Z"`, `"stale":false`, `"channel_split_available":false`,
		`"timezone":"Australia/Melbourne"`, `"market_code":"AU-VIC"`, `"total":2`, `"page":1`, `"page_size":20`,
		`"sku_code":"SKU1"`, `"rank":1`, `"last_7_days":{"window_days":7,`, `"net_units":9`,
	)
	payload, _ := json.Marshal(list.Items[1])
	if strings.Contains(string(payload), "sales_performance") {
		t.Fatalf("a row without sales performance rendered it: %s", payload)
	}
}

// A served Insights row carries more sales fields (weekly, in-stock
// figures) than the contract; consumers decode it and keep what they read.
func TestRankingRowDecodesTheServedRow(t *testing.T) {
	served := `{"sku_code":"SKU1","market_code":"AU-VIC","rank":3,"sales_performance":{"as_of":"2026-12-07T01:00:00Z","timezone":"Australia/Melbourne",` +
		`"last_7_days":{"window_days":7,"paid_order_count":2,"gross_units":5,"refunded_units":0,"net_units":5},"category_ranks":[],"weekly":{"weeks":26}}}`
	var row RankingRow
	if err := json.Unmarshal([]byte(served), &row); err != nil {
		t.Fatal(err)
	}
	if row.SKUCode != "SKU1" || row.Rank != 3 || row.SalesPerformance == nil || row.SalesPerformance.Last7Days.NetUnits != 5 {
		t.Fatalf("served row decoded as %+v", row)
	}
}

func TestRanksListJSONShape(t *testing.T) {
	list := RanksList{
		AsOf: time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC), Timezone: "Australia/Melbourne", MarketCode: "AU-VIC",
		RankingGeneration: "ranking-1", Total: 2, Page: 1, PageSize: 10,
		Items: []RanksRow{
			{SKUCode: "SKU1", CategoryRanks: []product.CategorySalesRank{{CategoryTagCode: "drinks", Rank: 1, Population: 4, WindowDays: 7, NetUnits: 9}}},
			{SKUCode: "SKU2", CategoryRanks: []product.CategorySalesRank{}},
		},
	}
	roundTrip(t, list,
		`"ranking_generation":"ranking-1"`, `"page_size":10`,
		`"category_ranks":[{"category_tag_code":"drinks","rank":1,"population":4,"window_days":7,"net_units":9}]`,
		`{"sku_code":"SKU2","category_ranks":[]}`,
	)
}

func TestCategoryRankListJSONShape(t *testing.T) {
	list := CategoryRankList{
		MarketCode: "AU-VIC", AsOf: time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC), Generation: "catrank-1",
		Items: []CategoryRankEntry{{SKUCode: "SKU1", CategoryCode: "drinks", Rank: 1}, {SKUCode: "SKU1", CategoryCode: "tea", Rank: 2}},
	}
	roundTrip(t, list,
		`"market_code":"AU-VIC"`, `"as_of":"2026-12-07T01:00:00Z"`, `"generation":"catrank-1"`,
		`{"sku_code":"SKU1","category_code":"drinks","rank":1}`,
	)
	payload, _ := json.Marshal(CategoryRankList{Items: []CategoryRankEntry{}})
	if !strings.Contains(string(payload), `"items":[]`) {
		t.Fatalf("empty list rendered %s", payload)
	}
}
