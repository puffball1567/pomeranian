package kir

import (
	"strings"
	"testing"
)

func TestCPPUnusedBindingEmission(t *testing.T) {
	call := ownedCall("tick", TypeI64)
	boolean := effectBool(true)
	m := Module{Version: Version, Name: "unused_bindings", Entry: "result", Functions: []Function{
		{Name: "Tick", Symbol: "tick", Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}},
		{Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{
			ownedDeclare("ignored", call),
			{Op: "block", Body: []Statement{{Op: "declare", Name: "flag", Type: TypeBool, Value: &boolean}}},
			ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"}),
		}},
	}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(cpp)
	if !strings.Contains(text, "[[maybe_unused]] std::int64_t l0 = tick();") || !strings.Contains(text, "[[maybe_unused]] bool l1 = true;") || strings.Count(text, "= tick();") != 1 {
		t.Fatal("unused binding lost initialization or declaration", text)
	}
}
