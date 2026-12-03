package kir

import (
	"bytes"
	"testing"
)

func TestStringNestedSignaturePolicy(t *testing.T) {
	callback := FunctionType([]Type{TypeString}, TypeString)
	for _, typ := range []Type{callback, FunctionType([]Type{callback}, TypeVoid), FunctionType(nil, callback), ArrayType(2, callback), RecordType([]RecordField{{"run", ArrayType(1, callback)}}), ArrayType(0, TypeString), ArrayType(2, TypeString), RecordType([]RecordField{{"text", TypeString}, {"rows", ArrayType(2, TypeString)}})} {
		if !typeUsesStrings(typ) {
			t.Fatalf("missed %s", typ)
		}
		m := testRecordModule()
		m.Functions = append(m.Functions, Function{Name: "Unused", Symbol: "unused", Result: TypeVoid, Parameters: []Value{{Name: "f", Type: typ}}})
		if !moduleUsesStrings(m) || validateMemoryPolicy(m) == nil {
			t.Fatal("implicit hosted dependency")
		}
		m.Memory = MemoryHosted
		code, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(code, []byte("#include <string>")) {
			t.Fatal("missing string declarations")
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("Go accepted nested string signature")
		}
	}
	for _, typ := range []Type{TypeI64, FunctionType([]Type{TypeI64}, TypeBool), ArrayType(1, FunctionType(nil, TypeVoid))} {
		if typeUsesStrings(typ) {
			t.Fatal("non-string signature requires strings")
		}
	}
}
