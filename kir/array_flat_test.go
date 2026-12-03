package kir

import (
	"strings"
	"testing"
)

func TestArrayFlatContract(t *testing.T) {
	for _, element := range []Type{TypeI64, TypeBool, TypeString, ArrayType(2, TypeU8), FunctionType([]Type{TypeI64}, TypeI64)} {
		e := Expression{Op: "array-flat", Type: ArrayType(0, element), Arguments: []Expression{{Op: "array-new", Type: ArrayType(0, ArrayType(2, element))}}}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}})}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "kir_flat_result[kir_flat_index++]") {
			t.Fatalf("flat %s: %v", element, err)
		}
		if strings.Contains(string(out), "kir_flat_result{}") {
			t.Fatal("flattening zero-initializes storage before overwriting every element")
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("unsupported backend accepted")
		}
		for _, mutate := range []func(*Expression){
			func(v *Expression) { v.Arguments = nil }, func(v *Expression) { v.Type = ArrayType(1, element) },
			func(v *Expression) { v.Name = "unexpected" }, func(v *Expression) { v.Fields = []string{"unexpected"} },
			func(v *Expression) { v.Arguments[0].Type = ArrayType(4096, ArrayType(2, element)) },
			func(v *Expression) { v.Arguments[0].Type = ArrayType(0, ArrayType(4097, element)) },
			func(v *Expression) { v.Arguments[0].Type = ArrayType(0, TypeI64) },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			mutate(&bad)
			if validateArrayFlat(bad) == nil {
				t.Fatal("invalid flat contract accepted")
			}
		}
	}
}
