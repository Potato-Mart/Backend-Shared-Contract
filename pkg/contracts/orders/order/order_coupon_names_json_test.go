package order_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	cartmodel "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/cart"
	sales "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/reservation"
)

// TestCouponNamesAreOptionalSnapshots pins v53.82.0: the coupon's localized
// names travel beside its code on the cart, the reservation and the order,
// and are omitted when empty so older records encode unchanged.
func TestCouponNamesAreOptionalSnapshots(t *testing.T) {
	names := []localization.LocalizedName{
		{Language: "en", Name: "Summer $5 off"},
		{Language: "zh-TW", Name: "夏日折 $5"},
		{Language: "zh-CN", Name: "夏日折 $5"},
	}
	wantNames := `"coupon_names":[{"language":"en","name":"Summer $5 off"},{"language":"zh-TW","name":"夏日折 $5"},{"language":"zh-CN","name":"夏日折 $5"}]`

	order := sales.Order{CouponCode: "SUMMER5", CouponNames: names}
	raw, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), wantNames) {
		t.Fatalf("order wire shape %s lacks %s", raw, wantNames)
	}
	var decoded sales.Order
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.CouponNames, names) {
		t.Fatalf("order coupon_names round trip = %+v", decoded.CouponNames)
	}

	cart := cartmodel.Cart{CouponCode: "SUMMER5", CouponNames: names}
	raw, err = json.Marshal(cart)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), wantNames) {
		t.Fatalf("cart wire shape %s lacks %s", raw, wantNames)
	}

	held := reservation.CouponBenefitReservation{CouponID: "cp-1", CouponCode: "SUMMER5", CouponNames: names}
	raw, err = json.Marshal(held)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), wantNames) {
		t.Fatalf("reservation wire shape %s lacks %s", raw, wantNames)
	}

	for _, value := range []any{
		sales.Order{CouponCode: "SUMMER5"},
		cartmodel.Cart{CouponCode: "SUMMER5"},
		reservation.CouponBenefitReservation{CouponCode: "SUMMER5"},
	} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "coupon_names") {
			t.Fatalf("%T without names must omit coupon_names: %s", value, raw)
		}
	}
}
