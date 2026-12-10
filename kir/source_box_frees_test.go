package kir

import (
	"strings"
	"testing"
)

func TestKoichiroFreesConsumesAtCallAndKeepsOwnerAvailableForRelease(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	value := Expression{Op: "constant", Type: TypeI64, Value: "42"}
	release := Function{Name: "Finish", Symbol: "finish", Result: TypeI64,
		Parameters: []Value{{Name: "owner", Type: owner}}, KoichiroFrees: []string{"owner"},
		Body: []Statement{ownedReturn(ownedRead(ownedVar("owner", owner)))}}
	entry := Function{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
		Body: []Statement{ownedReturn(ownedCall(release.Symbol, TypeI64, ownedNew(value)))}}
	m := Module{Version: Version, Name: "box_frees", Memory: MemoryHosted, Entry: entry.Symbol,
		Functions: []Function{release, entry}}
	if inferred := InferOwnership(m); inferred.Functions[0].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("@frees must consume its argument")
	}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !m.NeedsSourceKoichiro() || !strings.Contains(string(code), "kir_box_release_p0{p0}") ||
		!strings.Contains(string(code), "// @frees(payload)") {
		t.Fatal("missing the scope guard or checked release")
	}
	m.Functions[0].Body = append([]Statement{ownedDeclare("escaped", ownedVar("owner", owner))}, release.Body...)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "cannot be consumed") {
		t.Fatalf("accepted moving the parameter out of its release guard: %v", err)
	}
}
