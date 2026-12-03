package kir

import (
	"strings"
	"testing"
)

func TestArrayConcatContract(t *testing.T) {
	a := Expression{Op: "array-new", Type: ArrayType(0, TypeI64)}
	e := Expression{Op: "array-concat", Type: a.Type, Arguments: []Expression{a, a}}
	m := testRecordModule()
	length := Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}}
	m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "return", Value: &length}}}}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	out, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(out), "kir_concat_result") {
		t.Fatalf("emit: %v", err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("unsupported backend accepted")
	}
	e.Type = ArrayType(1, TypeI64)
	if validateArrayConcat(e) == nil {
		t.Fatal("wrong length accepted")
	}
	e.Type = a.Type
	e.Arguments[1].Type = ArrayType(0, TypeBool)
	if validateArrayConcat(e) == nil {
		t.Fatal("wrong element accepted")
	}
	e.Arguments = nil
	if validateArrayConcat(e) == nil {
		t.Fatal("arity accepted")
	}
}
