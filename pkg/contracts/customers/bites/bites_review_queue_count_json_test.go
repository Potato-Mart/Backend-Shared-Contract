package bites_test

import (
	"encoding/json"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/customers/bites"
)

func TestBitesReviewQueueCountWireShape(t *testing.T) {
	payload, err := json.Marshal(bites.BitesReviewQueueCount{Total: 5, Flagged: 2, Reported: 3})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got, want := string(payload), `{"total":5,"flagged":2,"reported":3}`; got != want {
		t.Fatalf("BitesReviewQueueCount JSON = %s, want %s", got, want)
	}
	payload, err = json.Marshal(bites.BitesReviewQueueCount{})
	if err != nil {
		t.Fatalf("marshal empty: %v", err)
	}
	if got, want := string(payload), `{"total":0,"flagged":0,"reported":0}`; got != want {
		t.Fatalf("empty BitesReviewQueueCount JSON = %s, want %s: zero counts must stay on the wire", got, want)
	}
	var decoded bites.BitesReviewQueueCount
	if err := json.Unmarshal([]byte(`{"total":7,"flagged":7,"reported":0}`), &decoded); err != nil || decoded != (bites.BitesReviewQueueCount{Total: 7, Flagged: 7}) {
		t.Fatalf("decode: %+v %v", decoded, err)
	}
}
