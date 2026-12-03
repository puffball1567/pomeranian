package kir

import (
	"strings"
	"testing"
)

func TestFailStopContract(t *testing.T) {
	m := testRecordModule()
	m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "trap"}}}}
	out, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(out), "kir_trap();") {
		t.Fatalf("trap emit: %v", err)
	}
	if StatementFallsThrough(m.Functions[0].Body[0]) {
		t.Fatal("trap falls through")
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("Go accepted fail-stop")
	}
	if !foreignStatefulFunctions(functionMap(m))["result"] {
		t.Fatal("trap effects missing")
	}
	m.Functions[0].Body = append(m.Functions[0].Body, Statement{Op: "trap"})
	if Validate(m) == nil {
		t.Fatal("unreachable accepted")
	}
	if validateTrap(Statement{Op: "trap", Name: "ignored"}) == nil {
		t.Fatal("trap metadata accepted")
	}
	e := Expression{Op: "runtime-assert", Type: TypeBool, Arguments: []Expression{{Op: "constant", Type: TypeBool, Value: "true"}}}
	if err := validateRuntimeAssertion(e); err != nil {
		t.Fatal(err)
	}
	if !expressionHasForeignEffects(e, nil) {
		t.Fatal("assert effects missing")
	}
	m.Functions[0].Result = TypeBool
	m.Functions[0].Body = []Statement{ownedReturn(e)}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("Go accepted assertion")
	}
	e.Arguments[0].Type = TypeI64
	if validateRuntimeAssertion(e) == nil {
		t.Fatal("integer assertion accepted")
	}
}
