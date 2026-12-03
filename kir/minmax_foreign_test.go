package kir

import "testing"

func TestMinMaxForeignDifferential(t *testing.T) {
	m := functionValueForeignModule()
	m.Name = "minmax_effects"
	u := TypeU32
	seed := ownedVar("seed", u)
	p := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), value)
	}
	lo := minMax("min", u, p(1, seed), p(2, effectConstant(7)))
	hi := minMax("max", u, p(3, seed), p(4, effectConstant(9)))
	values := []Expression{lo, hi, minMax("max", u, lo, hi), ownedCall("callback", u, lo, hi), minMax("min", u, ownedCall("callback", u, p(1, seed), p(2, effectConstant(7))), p(5, seed)), effectBinary("+", u, lo, hi)}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, value := range values {
			cond := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: []Statement{voidDiscard(ownedCall("v_record", TypeVoid, value, seed))}})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", u)))
	}
	checkArrayForeignDifferential(t, m, "testdata/minmax_effects_oracle.go", len(values), 9916)
}
