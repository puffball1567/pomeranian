package kir

import (
	"strings"
	"testing"
)

func TestArraySortContract(t *testing.T) {
	for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeString} {
		e := Expression{Op: "array-sorted", Type: ArrayType(0, element), Arguments: []Expression{{Op: "array-new", Type: ArrayType(0, element)}}}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}})}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "std::sort(") {
			t.Fatalf("sort %s: %v", element, err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("unsupported backend accepted")
		}
		for _, mutate := range []func(*Expression){
			func(v *Expression) { v.Type = ArrayType(1, element) },
			func(v *Expression) { v.Arguments = nil },
			func(v *Expression) { v.Name = "unexpected" },
			func(v *Expression) { v.Fields = []string{"unexpected"} },
		} {
			bad := e
			mutate(&bad)
			if validateArraySort(bad) == nil {
				t.Fatal("invalid sort contract accepted")
			}
		}
	}
	for _, element := range []Type{ArrayType(1, TypeI64), FunctionType([]Type{TypeI64}, TypeI64)} {
		e := Expression{Op: "array-sorted", Type: ArrayType(0, element), Arguments: []Expression{{Op: "array-new", Type: ArrayType(0, element)}}}
		if validateArraySort(e) == nil {
			t.Fatal("unordered element accepted")
		}
	}
}
