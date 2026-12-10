package koichirogate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The compiler's move-marked boxes require Koichiro to track the moved-from
// state of a generated RAII type. This control is analyzed only.
const moveContractControl = `
#include <memory>
#include <utility>
// @raii(KoichiroGateMoveBox)
struct KoichiroGateMoveBox {
  std::unique_ptr<int> value;
  int read() const noexcept { return *value; }
};
/* @moves(p0) */ int gateMoveSink(KoichiroGateMoveBox p0) noexcept { return p0.read(); }
int gateUseAfterMove() {
  KoichiroGateMoveBox gateMovedBox{std::make_unique<int>(11)};
  const int result = gateMoveSink(std::move(gateMovedBox));
  return result + gateMovedBox.read();
}
`

const ownedResultControl = `
#include <memory>
#include <utility>
// @raii(KoichiroGateReturnedBox)
struct KoichiroGateReturnedBox {
  std::unique_ptr<int> value;
  int read() const noexcept { return *value; }
};
/* @owns */ KoichiroGateReturnedBox gateMakeOwnedResult() {
  KoichiroGateReturnedBox owner{std::make_unique<int>(11)};
  return owner;
}
int gateUseAfterOwningReturn() {
  auto gateReturnedBox = gateMakeOwnedResult();
  auto next = std::move(gateReturnedBox);
  return next.read() + gateReturnedBox.read();
}
`

type ownershipMarker struct {
	line              int
	effect, parameter string
	function          string // The exact generated symbol for a named contract.
}

func ownershipMarkers(code string, overlays bool) (map[ownershipMarker]bool, error) {
	markers := make(map[ownershipMarker]bool)
	lines := strings.Split(code, "\n")
	for index, text := range lines {
		line := index + 1
		if overlay, ok := strings.CutPrefix(text, "// @contract "); overlays && ok &&
			index+1 < len(lines) && generatedOverlayDefinition(lines[index+1]) {
			if err := ownershipOverlayMarkers(overlay, line+1, markers); err != nil {
				return nil, err
			}
			continue
		}
		for {
			if rest, ok := strings.CutPrefix(text, "/* @owns */ "); ok {
				markers[ownershipMarker{line: line, effect: "@owns"}] = true
				text = rest
				continue
			}
			args, ok := strings.CutPrefix(text, "/* @moves(")
			if !ok {
				break
			}
			param, rest, ok := strings.Cut(args, ") */ ")
			if !ok {
				break
			}
			markers[ownershipMarker{line: line, effect: "@moves", parameter: param}] = true
			text = rest
		}
	}
	return markers, nil
}

func verifyOwnershipContracts(ctx context.Context, o Options) error {
	if len(o.Files) != 1 {
		return fmt.Errorf("source ownership contracts require one generated C++ implementation")
	}
	path, err := filepath.Abs(o.Files[0])
	if err != nil {
		return err
	}
	code, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	expected, err := ownershipMarkers(string(code), o.OverlayContracts > 0)
	if err != nil {
		return err
	}
	requested := map[string]int{"@moves": o.MoveContracts, "@owns": o.OwnsContracts}
	counts := make(map[string]int)
	overlays := 0
	for marker := range expected {
		if requested[marker.effect] == 0 {
			delete(expected, marker)
			continue
		}
		counts[marker.effect]++
		if marker.function != "" {
			overlays++
		}
	}
	if counts["@moves"] != o.MoveContracts || counts["@owns"] != o.OwnsContracts {
		return fmt.Errorf("generated C++ contains %d of %d @moves and %d of %d @owns contracts",
			counts["@moves"], o.MoveContracts, counts["@owns"], o.OwnsContracts)
	}
	if overlays != o.OverlayContracts {
		return fmt.Errorf("generated C++ contains %d of %d named ownership contract clauses", overlays, o.OverlayContracts)
	}
	if err := addBoxEscapeOwnershipMarkers(string(code), o.BoxEscapeIDs, expected); err != nil {
		return err
	}
	args := append([]string{"--emit-contracts", path, "--"}, o.ClangFlags...)
	out, err := exec.CommandContext(ctx, o.Tool, args...).Output()
	if err != nil {
		return fmt.Errorf("Koichiro ownership contract report: %w", err)
	}
	if o.BoxAllocator {
		if err := validateBoxAllocatorFamily(out, string(code)); err != nil {
			return err
		}
	}
	if o.FreesParameters > 0 {
		if err := validateBoxFreesContract(out, path, string(code), o.FreesParameters); err != nil {
			return err
		}
	}
	if len(o.BoxAdoptionIDs) != 0 {
		if err := validateBoxAdoptionContracts(out, path, string(code), o.BoxAdoptionIDs); err != nil {
			return err
		}
	}
	return validateOwnershipContracts(out, path, expected)
}

func validateOwnershipContracts(data []byte, path string, expected map[ownershipMarker]bool) error {
	var report struct {
		Version    int
		Tool, Kind string
		Contracts  []struct {
			Function, Effect, Param, File, DeclaredBy, Status string
			Line                                              int
			ImplementationSeen                                bool
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Koichiro ownership contract report: %w", err)
	}
	if report.Version != 1 || report.Tool != "koichiro" || report.Kind != "contract-set" || report.Contracts == nil {
		return fmt.Errorf("invalid Koichiro ownership contract report")
	}
	effects := make(map[string]bool)
	for marker := range expected {
		effects[marker.effect] = true
	}
	for _, c := range report.Contracts {
		if !effects[c.Effect] {
			continue
		}
		file, err := filepath.Abs(c.File)
		if err != nil {
			return fmt.Errorf("invalid Koichiro contract path: %w", err)
		}
		if file != path {
			continue
		}
		marker := ownershipMarker{line: c.Line, effect: c.Effect, parameter: c.Param}
		outputBridge := c.Effect == "@owns" && c.Param == "*out" &&
			strings.HasPrefix(c.Function, boxEscapeBridgePrefix) && c.DeclaredBy == "inline"
		if c.DeclaredBy == "overlay" || outputBridge {
			marker.function = c.Function
		}
		if !expected[marker] || c.Function == "" || !c.ImplementationSeen ||
			(c.DeclaredBy != "inline" && c.DeclaredBy != "overlay") ||
			(c.Status != "verified" && !(outputBridge && c.Status == "green")) {
			subject := c.Param
			if subject == "" {
				subject = c.Function
			}
			return fmt.Errorf("Koichiro reported an unverified or unexpected %s contract for %s at line %d", c.Effect, subject, c.Line)
		}
		delete(expected, marker)
	}
	missing := make(map[string]int)
	for marker := range expected {
		missing[marker.effect]++
	}
	for _, effect := range []string{"@moves", "@owns"} {
		if count := missing[effect]; count != 0 {
			return fmt.Errorf("Koichiro omitted %d verified %s contracts", count, effect)
		}
	}
	return nil
}
