package kir

import (
	"strings"
	"testing"
)

func TestKoichiroTerminalPathsSurviveKIRTransport(t *testing.T) {
	condition := Expression{Op: "constant", Type: TypeBool, Value: "true"}
	assertion := Expression{Op: "runtime-assert", Type: TypeBool, Arguments: []Expression{condition}}
	body := []Statement{
		{Op: "discard", Value: &assertion, KoichiroGotoNoreturn: true},
		{Op: "if", Condition: &condition, Else: []Statement{{Op: "trap", KoichiroGotoNoreturn: true}}},
		ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"}),
	}
	m := Module{Version: Version, Name: "terminal", Entry: "entry", Functions: []Function{
		{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: body},
	}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !decoded.NeedsSourceKoichiro() || decoded.KoichiroTerminalCount() != 2 {
		t.Fatal("serialized KIR lost a terminal path obligation")
	}
	code, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	if strings.Count(text, "// @goto_noreturn") != 2 || strings.Count(text, "(kir_trap)();") != 2 {
		t.Fatal("generated C++ lost an annotated label or compiler trap")
	}
	if err := validateTarget(decoded, BackendGo); err == nil || !strings.Contains(err.Error(), "Koichiro") {
		t.Fatalf("accepted a backend without the required native check: %v", err)
	}
	m.Functions[0].Body[2].KoichiroGotoNoreturn = true
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@goto_noreturn requires") {
		t.Fatalf("accepted a returning path as a terminal: %v", err)
	}
}
