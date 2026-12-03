package kir

import "testing"

func TestArrayRangeEditKIR(t *testing.T) {
	element := DynamicArrayType(TypeString)
	for _, array := range []Type{ArrayType(0, element), ArrayType(6, element), DynamicArrayType(element)} {
		result := ownedVar("input", array)
		value := ownedVar("value", element)
		position := ownedVar("position", TypeI64)
		for _, e := range []Expression{
			{Op: "array-fill-range", Type: array, Arguments: []Expression{result, value}},
			{Op: "array-fill-range", Type: array, Arguments: []Expression{result, value, position, position}},
			{Op: "array-copy-within", Type: array, Arguments: []Expression{result, position, position}},
			{Op: "array-copy-within", Type: array, Arguments: []Expression{result, position, position, position}},
		} {
			if err := validateArrayRangeEdit(Function{}, e); err != nil {
				t.Fatal(e.Op, array, err)
			}
			for _, mutate := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:1] },
				func(e *Expression) { e.Arguments[1].Type = TypeBool },
				func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) { e.TypeArguments = []Type{element} },
			} {
				invalid := e
				invalid.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&invalid)
				if err := validateArrayRangeEdit(Function{}, invalid); err == nil {
					t.Fatalf("malformed range edit accepted: %+v", invalid)
				}
			}
		}
	}
}
