package kir

import (
	"strings"
	"testing"
)

func TestArrayBuildContract(t *testing.T) {
	number := func(v string) Expression { return Expression{Op: "constant", Type: TypeI64, Value: v} }
	for _, op := range []string{"array-repeat", "array-slice"} {
		e := Expression{Op: op, Type: ArrayType(0, TypeI64), Arguments: []Expression{number("7"), number("0")}}
		if op == "array-slice" {
			e.Arguments = []Expression{{Op: "array-new", Type: ArrayType(0, TypeI64)}, number("0"), number("0")}
		}
		m := testRecordModule()
		length := Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}}
		m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "return", Value: &length}}}}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "kir_build_input") {
			t.Fatalf("emit: %v", err)
		}
		if strings.Contains(string(out), "kir_build_result{}") {
			t.Fatal("builder zero-initializes storage before overwriting every element")
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("unsupported backend accepted")
		}
		e.Type = ArrayType(1, TypeI64)
		if validateArrayBuild(e) == nil {
			t.Fatal("length mismatch accepted")
		}
		e.Type = ArrayType(0, TypeI64)
		e.Arguments[1] = number("-1")
		if validateArrayBuild(e) == nil {
			t.Fatal("negative bound accepted")
		}
		e.Arguments[1] = number("01")
		if validateArrayBuild(e) == nil {
			t.Fatal("noncanonical bound accepted")
		}
		e.Arguments = nil
		if validateArrayBuild(e) == nil {
			t.Fatal("wrong arity accepted")
		}
	}
}
