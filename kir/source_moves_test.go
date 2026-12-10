package kir

import (
	"strings"
	"testing"
)

func TestKoichiroMovesOwnerPassing(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	m := Module{Version: Version, Name: "move_contract", Memory: MemoryHosted, Entry: "result", Functions: []Function{
		{Name: "Consume", Symbol: "consume", Result: TypeI64, Parameters: []Value{{Name: "box", Type: owner}},
			KoichiroMoves: []string{"box"}, Body: []Statement{ownedReturn(ownedRead(ownedVar("box", owner)))}},
		{Name: "Forward", Symbol: "forward", Result: TypeI64, Parameters: []Value{{Name: "input", Type: owner}},
			Body: []Statement{ownedReturn(ownedCall("consume", TypeI64, ownedVar("input", owner)))}},
		{Name: "Result", Symbol: "result", Result: TypeI64, ExportC: true,
			Body: []Statement{ownedReturn(ownedCall("forward", TypeI64,
				ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"})))}},
	}}
	canonical := InferOwnership(m)
	if canonical.Functions[0].Parameters[0].Ownership != OwnershipConsume ||
		canonical.Functions[1].Parameters[0].Ownership != OwnershipConsume || !m.NeedsSourceKoichiro() {
		t.Fatal("the declared transfer did not propagate to callers")
	}
	cpp, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	code := string(cpp)
	if strings.Count(code, "/* @moves(p0) */") != 1 || !strings.Contains(code, "// @raii(kir_owned_scalar)") ||
		!strings.Contains(code, "std::move(p0)") {
		t.Fatalf("missing native transfer or checker attachment\n%s", code)
	}
	m.Functions[0].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "consuming Box parameter") {
		t.Fatalf("explicit borrow contradicted the transfer: %v", err)
	}
}
