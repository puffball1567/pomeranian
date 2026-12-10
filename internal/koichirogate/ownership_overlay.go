package koichirogate

import (
	"fmt"
	"strings"
)

// Frozen native adapters can also contain @contract directives. A source
// ownership overlay is emitted immediately above a private KIR definition.
func generatedOverlayDefinition(line string) bool {
	line = strings.TrimPrefix(line, "[[nodiscard]] ")
	return strings.HasPrefix(line, "[[maybe_unused]] static ") && strings.HasSuffix(line, " {")
}

// A raw argument to an opaque function makes the move depend on the named
// contract. C++ move construction cannot account for the finding on its own.
const overlayContractControl = `
#include <cstdlib>
// @contract gateOverlaySink { moves: gateIncoming }
int gateOverlaySink(int* gateIncoming) noexcept;
int gateUseAfterOverlayMove() {
  // @mem gate_overlay_resource { free: free, owner: gateOverlayMoved }
  int* gateOverlayMoved = (int*)malloc(sizeof(int));
  if (!gateOverlayMoved) return 0;
  *gateOverlayMoved = 42;
  const int result = gateOverlaySink(gateOverlayMoved);
  return result + *gateOverlayMoved;
}
`

func ownershipOverlayMarkers(content string, definition int, markers map[ownershipMarker]bool) error {
	name, clauses, found := strings.Cut(content, " { ")
	clauses, closed := strings.CutSuffix(clauses, " }")
	if name == "" || !found || !closed {
		return fmt.Errorf("invalid generated @contract at line %d", definition-1)
	}
	for _, clause := range strings.Split(clauses, ", ") {
		if clause == "owns" {
			markers[ownershipMarker{line: definition, effect: "@owns", function: name}] = true
			continue
		}
		moves, ok := strings.CutPrefix(clause, "moves: ")
		if !ok || len(strings.Fields(moves)) == 0 {
			return fmt.Errorf("invalid generated @contract clause at line %d", definition-1)
		}
		for _, parameter := range strings.Fields(moves) {
			markers[ownershipMarker{line: definition, effect: "@moves", parameter: parameter, function: name}] = true
		}
	}
	return nil
}
