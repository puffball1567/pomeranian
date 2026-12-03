package kir

import "testing"

func functionNilForeignModule() Module {
	m := functionValueForeignModule()
	m.Name = "function_nil_effects"
	u := TypeU32
	ref := callableRef("callback", []Type{u, u}, u)
	empty := nilFunction(ref.Type)
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), value)
	}
	value := ownedVar("value", u)
	even := effectBinary("==", TypeBool, effectBinary("&", u, value, effectConstant(1)), effectConstant(0))
	m.Functions = append(m.Functions, Function{Name: "Maybe", Symbol: "maybe_callback", Result: ref.Type, Parameters: []Value{{Name: "tag", Type: u}, {Name: "value", Type: u}}, Body: []Statement{voidDiscard(ownedCall("v_mark", u, ownedVar("tag", u))), {Op: "if", Condition: &even, Then: []Statement{ownedReturn(empty)}}, ownedReturn(ref)}})
	seed := ownedVar("seed", u)
	fvalue := ownedVar("f", ref.Type)
	factory := func(tag uint32, v Expression) Expression {
		return ownedCall("maybe_callback", ref.Type, effectConstant(tag), v)
	}
	mark := func(tag uint32) Statement { return voidDiscard(ownedCall("v_mark", u, effectConstant(tag))) }
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		isNil := nilFunctionTest(fvalue)
		or := effectBinary("||", TypeBool, nilFunctionTest(factory(1, seed)), nilFunctionTest(factory(2, effectBinary("+", u, seed, effectConstant(1)))))
		and := effectBinary("&&", TypeBool, nilFunctionTest(factory(1, seed)), nilFunctionTest(factory(2, seed)))
		both := effectBinary("==", TypeBool, nilFunctionTest(factory(1, seed)), nilFunctionTest(factory(2, seed)))
		data := callbackStorageValue(empty, factory(1, seed))
		path := callbackStoragePath(probe(2, effectConstant(1)))
		read := pathRead(ownedVar("data", data.Type), path)
		storageNil := nilFunctionTest(read)
		bodies := [][]Statement{
			{ownedDeclare("f", factory(1, seed)), {Op: "if", Condition: &isNil, Then: []Statement{mark(2)}, Else: []Statement{voidDiscard(ownedCall("v_record", TypeVoid, callableInvoke(fvalue, probe(3, seed), probe(5, effectConstant(7))), seed))}}},
			{{Op: "if", Condition: &or, Then: []Statement{mark(7)}, Else: []Statement{mark(8)}}},
			{{Op: "if", Condition: &and, Then: []Statement{mark(7)}, Else: []Statement{mark(8)}}},
			{{Op: "if", Condition: &both, Then: []Statement{mark(7)}, Else: []Statement{mark(8)}}},
			{ownedDeclare("data", data), {Op: "if", Condition: &storageNil, Then: []Statement{mark(7)}, Else: []Statement{mark(8)}}, {Op: "value-set", Name: "data", Type: data.Type, Path: path, Value: &empty}},
			{{Op: "declare", Name: "f", Type: ref.Type}, {Op: "if", Condition: &isNil, Then: []Statement{mark(7)}}, ownedAssign("f", factory(1, seed)), ownedAssign("f", empty), {Op: "if", Condition: &isNil, Then: []Statement{mark(8)}}},
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, body := range bodies {
			cond := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", u)))
	}
	return m
}
func TestFunctionNilForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, functionNilForeignModule(), "testdata/function_nil_effects_oracle.go", 6, 9915)
}
