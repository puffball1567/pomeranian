package kir

import (
	"strings"
	"testing"
)

func TestKoichiroOwnsResultStagesABox(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	factory := Function{Name: "Make", Symbol: "make_owner", Result: owner, KoichiroOwnsResult: true,
		Body: []Statement{ownedReturn(ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"}))}}
	entry := Function{Name: "Result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{
			ownedDeclare("fresh", ownedCall(factory.Symbol, owner)),
			ownedReturn(ownedRead(ownedVar("fresh", owner))),
		}}
	m := Module{Version: Version, Name: "owned_result_contract", Memory: MemoryHosted, Entry: entry.Symbol,
		Functions: []Function{factory, entry}}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	_, owns := m.KoichiroOwnershipContractCounts()
	if owns != 1 || !m.NeedsSourceKoichiro() || strings.Count(string(code), "/* @owns */") != 1 ||
		!strings.Contains(string(code), "return kir_owned_result_0;") {
		t.Fatal("lost the result contract or named transfer")
	}
	factory.Result = TypeI64
	if err := validateKoichiroOwnershipContracts(factory, nil); err == nil || !strings.Contains(err.Error(), "requires a Box result") {
		t.Fatalf("accepted non-owning result: %v", err)
	}
}
