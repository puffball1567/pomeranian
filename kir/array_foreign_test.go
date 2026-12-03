package kir

import "testing"

func foreignArrayModule() Module {
	m := foreignSwitchModule()
	m.Name = "array_foreign"
	typ := ArrayType(2, TypeU32)
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", TypeU32, effectConstant(tag), value)
	}
	record := func(a, b Expression) Statement { return voidDiscard(ownedCall("v_record", TypeVoid, a, b)) }
	array := ownedVar("a", typ)
	read := func(a, i Expression) Expression {
		return Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{a, i}}
	}
	seed := ownedVar("seed", TypeU32)
	m.Functions = append(m.Functions, Function{Name: "Make", Symbol: "array_make", Result: typ, Parameters: []Value{{Name: "seed", Type: TypeU32}}, Body: []Statement{
		ownedReturn(Expression{Op: "array-new", Type: typ, Arguments: []Expression{probe(1, seed), probe(2, effectBinary("+", TypeU32, seed, effectConstant(1)))}}),
	}}, Function{Name: "Consume", Symbol: "array_consume", Result: TypeVoid, Parameters: []Value{{Name: "a", Type: typ}, {Name: "v", Type: TypeU32}}, Body: []Statement{record(read(array, effectConstant(0)), ownedVar("v", TypeU32))}})
	makeArray := func() Expression { return ownedCall("array_make", typ, seed) }
	idx := probe(3, effectBinary("&", TypeU32, seed, effectConstant(1)))
	rhs := probe(4, seed)
	equal := effectBinary("==", TypeBool, makeArray(), makeArray())
	bodies := [][]Statement{
		{ownedDeclare("a", makeArray()), record(read(array, effectConstant(0)), read(array, effectConstant(1)))},
		{record(read(makeArray(), idx), probe(4, seed))},
		{ownedDeclare("a", makeArray()), {Op: "array-set", Name: "a", Type: typ, Index: &idx, Value: &rhs}, record(read(array, effectConstant(0)), read(array, effectConstant(1)))},
		{voidDiscard(ownedCall("array_consume", TypeVoid, makeArray(), probe(3, seed)))},
		{voidDiscard(Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{makeArray()}})},
		{{Op: "if", Condition: &equal, Then: []Statement{record(effectConstant(7), effectConstant(8))}}},
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, body := range bodies {
			condition := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &condition, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	}
	return m
}

func TestArrayForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, foreignArrayModule(), "testdata/array_foreign_oracle.go", 6, 9905)
}
