package kir

import "testing"

func TestFunctionCoalesceForeignDifferential(t *testing.T) {
	m := functionNilForeignModule()
	u := TypeU32
	seed := ownedVar("seed", u)
	ref := callableRef("callback", []Type{u, u}, u)
	m.Functions = append(m.Functions, Function{Name: "Forward", Symbol: "coalesce_forward", Result: ref.Type, Parameters: []Value{{Name: "f", Type: ref.Type}}, Body: []Statement{ownedReturn(ownedVar("f", ref.Type))}})
	choose := func(left, right Expression) Expression {
		return Expression{Op: "function-coalesce", Type: ref.Type, Arguments: []Expression{left, right}}
	}
	factory := func(tag uint32, value Expression) Expression {
		return ownedCall("maybe_callback", ref.Type, effectConstant(tag), value)
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		mode := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(0))
		first := choose(factory(1, seed), factory(2, effectBinary("+", u, seed, effectConstant(1))))
		second := choose(choose(factory(1, seed), factory(2, seed)), ref)
		invoke := func(value Expression) Statement {
			return voidDiscard(ownedCall("v_record", TypeVoid, callableInvoke(ownedCall("coalesce_forward", ref.Type, value), seed, effectConstant(7)), seed))
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed)), {Op: "if", Condition: &mode, Then: []Statement{invoke(first)}, Else: []Statement{invoke(second)}}, ownedReturn(ownedCall("v_peek", u))}
	}
	checkArrayForeignDifferential(t, m, "testdata/function_coalesce_oracle.go", 2, 9921)
}
