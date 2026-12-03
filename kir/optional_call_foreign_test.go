package kir

import "testing"

func TestOptionalCallForeignDifferential(t *testing.T) {
	m := functionNilForeignModule()
	u := TypeU32
	seed := ownedVar("seed", u)
	typ := FunctionType([]Type{u, u}, u)
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		callee := ownedCall("maybe_callback", typ, effectConstant(1), seed)
		probe := func(tag uint32, value Expression) Expression {
			return ownedCall("switch_probe", u, effectConstant(tag), value)
		}
		call := Expression{Op: "optional-call", Type: TypeVoid, Arguments: []Expression{callee, probe(2, seed), probe(3, effectConstant(7))}}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed)), voidDiscard(call), ownedReturn(ownedCall("v_peek", u))}
	}
	checkArrayForeignDifferential(t, m, "testdata/optional_call_oracle.go", 1, 9929)
}
