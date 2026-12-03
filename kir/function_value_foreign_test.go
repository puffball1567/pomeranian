package kir

import "testing"

func functionValueForeignModule() Module {
	m := foreignSwitchModule()
	m.Name = "function_value_effects"
	u := TypeU32
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), value)
	}
	ref := callableRef("callback", []Type{u, u}, u)
	a, b := ownedVar("a", u), ownedVar("b", u)
	m.Functions = append(m.Functions,
		Function{Name: "Callback", Symbol: "callback", Result: u, Parameters: []Value{{Name: "a", Type: u}, {Name: "b", Type: u}}, Body: []Statement{voidDiscard(probe(4, a)), ownedReturn(effectBinary("^", u, a, b))}},
		Function{Name: "Select", Symbol: "select_callback", Result: ref.Type, Parameters: []Value{{Name: "tag", Type: u}}, Body: []Statement{voidDiscard(ownedCall("v_mark", u, ownedVar("tag", u))), ownedReturn(ref)}},
		Function{Name: "Invoke", Symbol: "invoke_callback", Result: u, Parameters: []Value{{Name: "f", Type: ref.Type}, {Name: "a", Type: u}, {Name: "b", Type: u}}, Body: []Statement{ownedReturn(callableInvoke(ownedVar("f", ref.Type), a, b))}},
	)
	seed := ownedVar("seed", u)
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		selected := ownedCall("select_callback", ref.Type, effectConstant(1))
		call := callableInvoke(selected, probe(2, seed), probe(3, effectConstant(7)))
		values := []Expression{
			call,
			effectBinary("+", u, call, probe(5, seed)),
			effectBinary("^", u, probe(5, seed), call),
			ownedCall("invoke_callback", u, selected, probe(2, seed), probe(3, effectConstant(7))),
			effectBinary("+", u, ownedCall("invoke_callback", u, ref, probe(2, seed), probe(3, effectConstant(7))), probe(5, seed)),
			callableInvoke(selected, call, probe(6, seed)),
		}
		for mode, value := range values {
			cond := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: []Statement{voidDiscard(ownedCall("v_record", TypeVoid, value, seed))}})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", u)))
	}
	return m
}
func TestFunctionValueForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, functionValueForeignModule(), "testdata/function_value_effects_oracle.go", 6, 9913)
}
