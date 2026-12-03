package kir

import "testing"

func TestFunctionSelectValidation(t *testing.T) {
	typ := FunctionType([]Type{TypeI64}, TypeI64)
	f := Expression{Op: "function-ref", Type: typ, Target: "callback"}
	e := selectValue(effectBool(true), f, f)
	if err := validateSelect(e); err != nil {
		t.Fatal(err)
	}
	e.Arguments[2].Type = FunctionType([]Type{TypeI64}, TypeVoid)
	if validateSelect(e) == nil {
		t.Fatal("different function signatures accepted")
	}
	e.Arguments[2] = ownedNew(effectConstant(1))
	if validateSelect(e) == nil {
		t.Fatal("owned branch accepted")
	}
}
