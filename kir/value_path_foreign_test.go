package kir

import "testing"

func mixedPathForeignModule() Module {
	m := foreignSwitchModule()
	m.Name = "value_path_effects"
	typ := mixedPathType()
	seed := ownedVar("seed", TypeU32)
	i := effectBinary("&", TypeU32, seed, effectConstant(1))
	j := effectBinary("&", TypeU32, effectBinary(">>", TypeU32, seed, effectConstant(1)), effectConstant(1))
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", TypeU32, effectConstant(tag), value)
	}
	plain := mixedPath(i, j)
	path := mixedPath(probe(1, i), probe(2, j))
	data := ownedVar("data", typ)
	setup := []Statement{{Op: "declare", Name: "data", Type: typ}, {Op: "value-set", Name: "data", Type: typ, Path: plain, Value: &seed}}
	m.Functions = append(m.Functions, Function{Name: "Make", Symbol: "path_make", Result: typ, Parameters: []Value{{Name: "seed", Type: TypeU32}}, Body: append(append([]Statement{}, setup...), voidDiscard(probe(4, seed)), ownedReturn(data))})
	for fi := range m.Functions {
		f := &m.Functions[fi]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode := 0; mode < 15; mode++ {
			body := append([]Statement{}, setup...)
			rhs := probe(3, effectConstant(3))
			s := Statement{Op: "value-update", Name: "data", Type: typ, Path: path, Value: &rhs}
			if mode < 13 {
				s.Operator = arrayUpdateOperators[mode]
				if mode >= 11 {
					s.Operator = []string{"+", "-"}[mode-11]
					rhs = effectConstant(1)
				}
				body = append(body, s)
			} else if mode == 13 {
				s.Op = "value-set"
				rhs = probe(3, seed)
				body = append(body, s)
			}
			read := pathRead(data, plain)
			if mode == 14 {
				read = pathRead(ownedCall("path_make", typ, seed), path)
			}
			body = append(body, voidDiscard(ownedCall("v_record", TypeVoid, read, seed)))
			cond := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	}
	return m
}
func TestValuePathForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, mixedPathForeignModule(), "testdata/value_path_effects_oracle.go", 15, 9912)
}
