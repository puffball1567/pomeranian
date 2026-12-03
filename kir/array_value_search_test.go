package kir

import "testing"

func TestArrayValueSearchContract(t *testing.T) {
	for _, op := range []string{"array-index-of", "array-last-index-of", "array-includes-value"} {
		typ := ArrayType(2, TypeI64)
		e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{{Type: typ}, {Type: TypeI64}}}
		if op == "array-includes-value" {
			e.Type = TypeBool
		}
		if err := validateArrayValueSearch(e); err != nil {
			t.Fatal(err)
		}
		withStart := e
		withStart.Arguments = append(append([]Expression(nil), e.Arguments...), Expression{Type: TypeI64})
		if err := validateArrayValueSearch(withStart); err != nil {
			t.Fatal(err)
		}
		for _, typ := range []Type{TypeU64, TypeBool, TypeString, TypeI32} {
			bad := withStart
			bad.Arguments = []Expression{{Type: ArrayType(2, TypeI64)}, {Type: TypeI64}, {Type: typ}}
			if validateArrayValueSearch(bad) == nil {
				t.Fatalf("accepted start type %s", typ)
			}
		}
		bad := e
		bad.Arguments = nil
		if validateArrayValueSearch(bad) == nil {
			t.Fatal("arity")
		}
		bad = e
		bad.Name = "extra"
		if validateArrayValueSearch(bad) == nil {
			t.Fatal("metadata")
		}
		bad = e
		bad.Type = TypeString
		if validateArrayValueSearch(bad) == nil {
			t.Fatal("result")
		}
		bad = e
		bad.Arguments = []Expression{{Type: typ}, {Type: TypeBool}}
		if validateArrayValueSearch(bad) == nil {
			t.Fatal("needle")
		}
		f := FunctionType(nil, TypeI64)
		bad = e
		bad.Arguments = []Expression{{Type: ArrayType(1, f)}, {Type: f}}
		if validateArrayValueSearch(bad) == nil {
			t.Fatal("callback comparison")
		}
	}
}
