package packaging

import (
	"encoding/json"
	"testing"
)

// The comment on PackageCompositionSnapshot tells readers components can be
// null; this pins both encodings and that both decode as empty.
func TestPackageCompositionSnapshotComponentsCanBeNull(t *testing.T) {
	for wire, value := range map[string]PackageCompositionSnapshot{
		`{"total_base_units":0,"components":null}`: {},
		`{"total_base_units":0,"components":[]}`:   {Components: []PackageComponentSnapshot{}},
	} {
		payload, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if string(payload) != wire {
			t.Errorf("composition = %s, want %s", payload, wire)
		}
		var decoded PackageCompositionSnapshot
		if err := json.Unmarshal([]byte(wire), &decoded); err != nil || len(decoded.Components) != 0 {
			t.Errorf("decode %s = %+v, %v", wire, decoded, err)
		}
	}
}
