package kir

import (
	"strings"
	"testing"
)

func TestLayoutQueryContract(t *testing.T) {
	for _, op := range []string{"layout-size", "layout-align"} {
		for _, typ := range []Type{TypeI64, ArrayType(0, TypeU8), RecordType([]RecordField{{Name: "x", Type: TypeBool}})} {
			e := Expression{Op: op, Type: TypeI64, TypeArguments: []Type{typ}}
			m := testRecordModule()
			m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(e)}}}
			out, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(out), "static_cast<std::int64_t>") {
				t.Fatalf("layout: %v", err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("Go accepted C++ layout query")
			}
			if expressionHasForeignEffects(e, nil) {
				t.Fatal("layout query marked stateful")
			}
			e.TypeArguments = []Type{FunctionType(nil, TypeI64)}
			if validateLayoutQuery(e) == nil {
				t.Fatal("function layout accepted")
			}
			e.TypeArguments = []Type{typ}
			e.Arguments = []Expression{{Op: "constant", Type: TypeI64, Value: "0"}}
			if validateLayoutQuery(e) == nil {
				t.Fatal("runtime operand accepted")
			}
		}
	}
}
