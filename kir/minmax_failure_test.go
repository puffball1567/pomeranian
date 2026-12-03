package kir

import "testing"

func TestMinMaxFailureOrder(t *testing.T) {
	m := functionValueForeignModule()
	u := TypeU32
	p := func(tag, value uint32) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), effectConstant(value))
	}
	divide := effectBinary("/", u, p(1, 1), p(2, 0))
	mm := func(args ...Expression) Expression { return minMax("min", u, args...) }
	values := []Expression{
		mm(divide, p(3, 3)),
		minMax("max", u, p(3, 3), divide),
		ownedCall("callback", u, mm(divide, p(3, 3)), p(5, 5)),
		mm(ownedCall("callback", u, divide, p(3, 3)), p(5, 5)),
		mm(effectBinary("+", u, divide, mm(p(3, 3), p(4, 4))), p(5, 5)),
		mm(mm(divide, p(3, 3)), p(5, 5)),
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = nil
		for mode, value := range values {
			cond := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: []Statement{voidDiscard(value)}})
		}
		f.Body = append(f.Body, ownedReturn(effectConstant(0)))
	}
	checkNativeFailureTrace(t, m, "testdata/minmax_failure_oracle.go", len(values))
}
