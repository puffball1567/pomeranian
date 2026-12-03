package kir

import "testing"

func TestSequenceWriteKIR(t *testing.T) {
	for _, tc := range []struct {
		op      string
		shape   Type
		element Type
	}{
		{"sequence-with", ArrayType(0, TypeI64), TypeI64},
		{"sequence-with", ArrayType(3, TypeString), TypeString},
		{"sequence-with", DynamicArrayType(TypeBool), TypeBool},
		{"sequence-with", TypeString, TypeU8},
		{"sequence-write", TypeString, TypeU8},
	} {
		e := Expression{Op: tc.op, Type: dynamicArrayResult(tc.shape), Arguments: []Expression{
			ownedVar("input", tc.shape), ownedVar("index", TypeU64), ownedVar("replacement", tc.element),
		}}
		if err := validateSequenceWrite(Function{}, e); err != nil {
			t.Fatal(tc, err)
		}
		for _, change := range []func(*Expression){
			func(e *Expression) { e.Arguments = e.Arguments[:2] },
			func(e *Expression) { e.Arguments[1].Type = TypeF64 },
			func(e *Expression) { e.Arguments[2].Type = TypeI8 },
			func(e *Expression) { e.Type = dynamicArrayResult(tc.element) },
			func(e *Expression) { e.TypeArguments = []Type{tc.element} },
		} {
			invalid := e
			invalid.Arguments = append([]Expression(nil), e.Arguments...)
			change(&invalid)
			if err := validateSequenceWrite(Function{}, invalid); err == nil {
				t.Fatalf("invalid update accepted: %+v", invalid)
			}
		}
		if tc.shape != TypeString {
			e.Op = "sequence-write"
			if validateSequenceWrite(Function{}, e) == nil {
				t.Fatal("byte-string write accepted an array")
			}
		}
	}
}
