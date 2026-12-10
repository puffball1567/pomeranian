package kir

import (
	"strings"
	"testing"
)

func TestKoichiroOwnershipOverlayUsesNativeFunctionAndParameterNames(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	transfer := Function{Name: "Forward", Symbol: "kir_forward", Result: owner,
		Parameters:               []Value{{Name: "bias", Type: TypeI64}, {Name: "input", Type: owner}},
		KoichiroOwnershipOverlay: true, KoichiroMoves: []string{"input"}, KoichiroOwnsResult: true,
		Body: []Statement{ownedReturn(ownedVar("input", owner))}}
	entry := Function{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
		Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}}
	m := Module{Version: Version, Name: "ownership_overlay", Memory: MemoryHosted, Entry: entry.Symbol,
		Functions: []Function{transfer, entry}}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if m.KoichiroOwnershipOverlayCount() != 2 || !m.NeedsSourceKoichiro() ||
		strings.Count(string(code), "// @contract kir_forward { owns, moves: p1 }\n") != 1 ||
		strings.Contains(string(code), "/* @moves(") {
		t.Fatalf("invalid named C++ contract:\n%s", code)
	}
	executable, err := EmitExecutable(m, BackendCPP)
	if err != nil || !strings.Contains(string(executable), "// @contract kir_executable_0 { owns, moves: p1 }\n") {
		t.Fatalf("lost the named contract during executable symbol remapping: %v", err)
	}
	m.Functions[0].KoichiroMoves, m.Functions[0].KoichiroOwnsResult = nil, false
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@contract requires an ownership clause") {
		t.Fatalf("accepted an empty named contract: %v", err)
	}
}
