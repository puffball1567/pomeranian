package kir

import (
	"strings"
	"testing"
)

func TestStaticAssertionContract(t *testing.T) {
	for _, value := range []string{"true", "false"} {
		e := Expression{Op: "static-assert", Type: TypeBool, Arguments: []Expression{{Op: "constant", Type: TypeBool, Value: value}}}
		m := testRecordModule()
		m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeBool, ExportC: true, Body: []Statement{ownedReturn(e)}}}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "static_assert(") {
			t.Fatalf("emit assertion: %v", err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("Go accepted C++ assertion")
		}
		e.Arguments[0] = Expression{Op: "variable", Name: "input", Type: TypeBool}
		if validateStaticAssertion(e) == nil {
			t.Fatal("runtime value accepted")
		}
		e.Arguments = nil
		if validateStaticAssertion(e) == nil {
			t.Fatal("missing condition accepted")
		}
	}
}
