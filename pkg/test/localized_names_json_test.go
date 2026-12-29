package pkg_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/cart"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/orders"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/fulfilment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/procurement"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse"
)

// TestNamesByLanguageAreOptionalBesideTheSingleName locks the v53.95 lists on
// every record that has one: the single name keeps its key and type, a record
// written before the list decodes and re-encodes without it, and three
// languages round-trip in order.
func TestNamesByLanguageAreOptionalBesideTheSingleName(t *testing.T) {
	names := []localization.LocalizedName{
		{Language: "en", Name: "Coconut Milk"},
		{Language: "zh-TW", Name: "椰奶"},
		{Language: "zh-CN", Name: "椰奶"},
	}
	const wireNames = `[{"language":"en","name":"Coconut Milk"},{"language":"zh-TW","name":"椰奶"},{"language":"zh-CN","name":"椰奶"}]`
	for _, tc := range []struct {
		model               any
		listField           string
		singleKey, listKey  string
		singleAlwaysPresent bool
	}{
		{warehouse.Depot{}, "Names", "name", "names", true},
		{warehouse.StockLocation{}, "Names", "name", "names", false},
		{classification.Supplier{}, "Names", "name", "names", false},
		{procurement.PurchaseOrder{}, "SupplierNames", "supplier_name", "supplier_names", false},
		{procurement.PurchaseOrderItem{}, "ProductNames", "product_name", "product_names", true},
		{procurement.PurchaseReceiptItem{}, "ProductNames", "product_name", "product_names", false},
		{fulfilment.PackingLine{}, "ProductNames", "product_name", "product_names", false},
		{fulfilment.PackingDiscrepancy{}, "ProductNames", "product_name", "product_names", false},
		{cart.CartItem{}, "ProductNames", "product_name", "product_names", true},
		{order.OrderItem{}, "ProductNames", "product_name", "product_names", true},
		{order.OrderLineSummary{}, "ProductNames", "product_name", "product_names", true},
		{event.OrderEditedItemSnapshot{}, "ProductNames", "product_name", "product_names", true},
	} {
		modelType := reflect.TypeOf(tc.model)
		t.Run(modelType.String(), func(t *testing.T) {
			decode := func(wire string) (reflect.Value, map[string]json.RawMessage) {
				t.Helper()
				value := reflect.New(modelType)
				if err := json.Unmarshal([]byte(wire), value.Interface()); err != nil {
					t.Fatalf("decode %s: %v", wire, err)
				}
				payload, err := json.Marshal(value.Interface())
				if err != nil {
					t.Fatalf("encode: %v", err)
				}
				var keys map[string]json.RawMessage
				if err := json.Unmarshal(payload, &keys); err != nil {
					t.Fatalf("encoded value is not an object: %v", err)
				}
				return value.Elem(), keys
			}

			for _, absent := range []string{``, `,"` + tc.listKey + `":null`, `,"` + tc.listKey + `":[]`} {
				value, keys := decode(`{"` + tc.singleKey + `":"Primary"` + absent + `}`)
				if value.FieldByName(tc.listField).Len() != 0 {
					t.Errorf("%q decoded a name list", absent)
				}
				if _, present := keys[tc.listKey]; present {
					t.Errorf("a record without names emits %s", tc.listKey)
				}
				if string(keys[tc.singleKey]) != `"Primary"` {
					t.Errorf("%s = %s, want the unchanged string", tc.singleKey, keys[tc.singleKey])
				}
			}

			value, keys := decode(`{"` + tc.singleKey + `":"Primary","` + tc.listKey + `":` + wireNames + `}`)
			if got := value.FieldByName(tc.listField).Interface(); !reflect.DeepEqual(got, names) {
				t.Errorf("%s = %+v, want %+v", tc.listField, got, names)
			}
			if string(keys[tc.listKey]) != wireNames {
				t.Errorf("%s = %s, want %s", tc.listKey, keys[tc.listKey], wireNames)
			}

			_, keys = decode(`{}`)
			if _, present := keys[tc.singleKey]; present != tc.singleAlwaysPresent {
				t.Errorf("%s present without a value = %v, want %v", tc.singleKey, present, tc.singleAlwaysPresent)
			}
		})
	}
}

// PartyRef also describes people such as an order's buyer, so names by language
// belong on the records that embed it.
func TestPartyRefHasNoNamesByLanguage(t *testing.T) {
	partyType := reflect.TypeOf(party.PartyRef{})
	for index := 0; index < partyType.NumField(); index++ {
		if key := strings.Split(partyType.Field(index).Tag.Get("json"), ",")[0]; key == "names" {
			t.Fatal("PartyRef must not carry names")
		}
	}
}
