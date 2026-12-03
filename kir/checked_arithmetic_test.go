package kir

import "testing"

func TestCheckedArithmeticContract(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
		for _, op := range []string{"checked-add", "checked-sub", "checked-mul"} {
			e := Expression{Op: op, Type: checkedArithmeticType(typ), Arguments: []Expression{{Op: "constant", Type: typ, Value: "1"}, {Op: "constant", Type: typ, Value: "2"}}}
			m := testRecordModule()
			m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "convert", Type: TypeI64, Target: string(TypeI64), Arguments: []Expression{{Op: "record-field", Type: typ, Name: "value", Arguments: []Expression{e}}}})}
			if _, err := EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("Go accepted native overflow intrinsic")
			}
			for _, mutate := range []func(*Expression){func(e *Expression) { e.Type = TypeI64 }, func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Arguments[1].Type = TypeBool }, func(e *Expression) { e.Operator = "+" }} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&bad)
				if validateCheckedArithmetic(bad) == nil {
					t.Fatal("invalid operation accepted")
				}
			}
		}
	}
}
