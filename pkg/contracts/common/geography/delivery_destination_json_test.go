package geography

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDeliveryDestinationScopeJSON(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scope DeliveryDestinationScope
		wire  string
	}{
		{name: "unrestricted omits both lists", wire: `{}`},
		{name: "empty lists are omitted", scope: DeliveryDestinationScope{AdministrativeAreaCodes: []SubdivisionCode{}, ShippingZoneIDs: []string{}}, wire: `{}`},
		{name: "administrative areas only", scope: DeliveryDestinationScope{AdministrativeAreaCodes: []SubdivisionCode{"AU-VIC", "AU-NSW"}}, wire: `{"administrative_area_codes":["AU-VIC","AU-NSW"]}`},
		{name: "shipping zones only", scope: DeliveryDestinationScope{ShippingZoneIDs: []string{"zone_mel_metro"}}, wire: `{"shipping_zone_ids":["zone_mel_metro"]}`},
		{name: "both lists", scope: DeliveryDestinationScope{AdministrativeAreaCodes: []SubdivisionCode{"AU-NSW"}, ShippingZoneIDs: []string{"zone_mel_metro"}}, wire: `{"administrative_area_codes":["AU-NSW"],"shipping_zone_ids":["zone_mel_metro"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.scope)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tc.wire {
				t.Fatalf("DeliveryDestinationScope JSON = %s, want %s", data, tc.wire)
			}
			var decoded DeliveryDestinationScope
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if len(tc.scope.AdministrativeAreaCodes) == 0 && len(tc.scope.ShippingZoneIDs) == 0 {
				if decoded.AdministrativeAreaCodes != nil || decoded.ShippingZoneIDs != nil {
					t.Fatalf("unrestricted scope decoded with lists: %#v", decoded)
				}
				return
			}
			if !reflect.DeepEqual(decoded, tc.scope) {
				t.Fatalf("DeliveryDestinationScope round-trip = %#v, want %#v", decoded, tc.scope)
			}
		})
	}
}

func TestDeliveryDestinationJSON(t *testing.T) {
	for _, tc := range []struct {
		name string
		fact DeliveryDestination
		wire string
	}{
		{name: "unresolved omits both values", wire: `{}`},
		{name: "administrative area only", fact: DeliveryDestination{AdministrativeAreaCode: "AU-NSW"}, wire: `{"administrative_area_code":"AU-NSW"}`},
		{name: "shipping zone only", fact: DeliveryDestination{ShippingZoneID: "zone_mel_metro"}, wire: `{"shipping_zone_id":"zone_mel_metro"}`},
		{name: "both values", fact: DeliveryDestination{AdministrativeAreaCode: "AU-VIC", ShippingZoneID: "zone_mel_metro"}, wire: `{"administrative_area_code":"AU-VIC","shipping_zone_id":"zone_mel_metro"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.fact)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tc.wire {
				t.Fatalf("DeliveryDestination JSON = %s, want %s", data, tc.wire)
			}
			var decoded DeliveryDestination
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded != tc.fact {
				t.Fatalf("DeliveryDestination round-trip = %#v, want %#v", decoded, tc.fact)
			}
		})
	}
}

// TestDeliveryDestinationIsOmittedFromCarrierWhenAbsent proves the optional
// pointer form a carrier uses for pickup and POS orders adds no JSON key.
func TestDeliveryDestinationIsOmittedFromCarrierWhenAbsent(t *testing.T) {
	type carrier struct {
		DeliveryDestination *DeliveryDestination `json:"delivery_destination,omitempty"`
	}
	data, err := json.Marshal(carrier{})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{}` {
		t.Fatalf("absent delivery destination JSON = %s, want {}", data)
	}
	data, err = json.Marshal(carrier{DeliveryDestination: &DeliveryDestination{AdministrativeAreaCode: "AU-NSW", ShippingZoneID: "zone_syd_metro"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"delivery_destination":{"administrative_area_code":"AU-NSW","shipping_zone_id":"zone_syd_metro"}}`; string(data) != want {
		t.Fatalf("delivery destination carrier JSON = %s, want %s", data, want)
	}
}
