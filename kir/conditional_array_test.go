package kir

import "testing"

func TestArraySelectValidation(t *testing.T) {
	typ := ArrayType(1, TypeI64)
	value := Expression{Op: "array-new", Type: typ, Arguments: []Expression{effectConstant(3)}}
	choice := selectValue(effectBool(true), value, value)
	if err := validateSelect(choice); err != nil {
		t.Fatal(err)
	}
	choice.Arguments[2].Type = ArrayType(2, TypeI64)
	if err := validateSelect(choice); err == nil {
		t.Fatal("different shapes accepted")
	}
	choice.Arguments[2] = ownedNew(effectConstant(3))
	if err := validateSelect(choice); err == nil {
		t.Fatal("owned branch accepted")
	}
}
