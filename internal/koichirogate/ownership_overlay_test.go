package koichirogate

import "testing"

func TestOwnershipOverlayMarkersSelectGeneratedDefinition(t *testing.T) {
	const code = `// @contract adapter { borrows: input }
inline int adapter(const int* input) { return *input; }
// @contract generated { owns, moves: p0 p2 }
[[nodiscard]] [[maybe_unused]] static Box generated(Box p0, int p1, Box p2) noexcept {
  return p0;
}
`
	markers, err := ownershipMarkers(code, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(markers) != 3 || !markers[ownershipMarker{line: 4, effect: "@moves", parameter: "p2", function: "generated"}] {
		t.Fatalf("unmatched named contract markers: %v", markers)
	}
}
