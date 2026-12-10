package kir

import (
	"strings"
	"testing"
)

func TestKoichiroBoxMoveChecksTheDeclarationAndAssignment(t *testing.T) {
	typ := OwnedScalarType(TypeI64)
	source := ownedVar("source", typ)
	declare := ownedDeclare("saved", source)
	declare.KoichiroMove = true
	assign := ownedAssign("destination", ownedVar("saved", typ))
	assign.KoichiroMove = true
	m := Module{Version: Version, Name: "box_move", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{
		Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
		Body: []Statement{
			ownedDeclare("source", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"})),
			declare,
			ownedDeclare("destination", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "0"})),
			assign,
			ownedReturn(ownedRead(ownedVar("destination", typ))),
		},
	}}}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !m.NeedsSourceKoichiro() || !strings.Contains(string(code), "// @raii(kir_owned_scalar)") ||
		strings.Count(string(code), "); // @move\n") != 2 {
		t.Fatal("lost a move marker or its ownership verification request")
	}
	m.Functions[0].Body[3].Name = assign.Value.Name
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@move requires a matching Box variable") {
		t.Fatalf("accepted a move to the source itself: %v", err)
	}
}
