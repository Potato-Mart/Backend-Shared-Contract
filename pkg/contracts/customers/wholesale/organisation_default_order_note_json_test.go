package wholesale_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/wholesale"
)

// Absent and "" differ on a write (keep, clear), so both must survive a round
// trip.
func TestWholesaleOrganisationDefaultOrderNoteKeepsAbsentAndEmptyApart(t *testing.T) {
	note, empty := "Back door, call Ray before unloading", ""
	for name, tc := range map[string]struct {
		wire string
		want *string
	}{
		"absent":      {`{}`, nil},
		"cleared":     {`{"default_order_note":""}`, &empty},
		"with a note": {`{"default_order_note":"Back door, call Ray before unloading"}`, &note},
	} {
		t.Run(name, func(t *testing.T) {
			var organisation wholesale.WholesaleOrganisation
			if err := json.Unmarshal([]byte(tc.wire), &organisation); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !reflect.DeepEqual(organisation.DefaultOrderNote, tc.want) {
				t.Fatalf("note = %v, want %v", organisation.DefaultOrderNote, tc.want)
			}
			payload, err := json.Marshal(organisation)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			var got, want map[string]any
			if err := json.Unmarshal(payload, &got); err != nil {
				t.Fatalf("decode encoded value: %v", err)
			}
			if err := json.Unmarshal([]byte(tc.wire), &want); err != nil {
				t.Fatalf("decode wire: %v", err)
			}
			gotNote, gotPresent := got["default_order_note"]
			wantNote, wantPresent := want["default_order_note"]
			if gotPresent != wantPresent || gotNote != wantNote {
				t.Fatalf("encoded note = %v (present %v), want %v (present %v)", gotNote, gotPresent, wantNote, wantPresent)
			}
		})
	}
}

// The note is staff-only: the summary goes to buyers in their session and
// access responses.
func TestWholesaleOrganisationSummaryHasNoDefaultOrderNote(t *testing.T) {
	if _, ok := reflect.TypeOf(wholesale.WholesaleOrganisationSummary{}).FieldByName("DefaultOrderNote"); ok {
		t.Fatal("the buyer-facing summary must not carry the staff order note")
	}
}
