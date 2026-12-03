package kir

import "testing"

func nestedArrayRead(base Expression, indices ...Expression) Expression {
	for _, index := range indices {
		_, element, _ := ArrayInfo(base.Type)
		base = Expression{Op: "array-index", Type: element, Arguments: []Expression{base, index}}
	}
	return base
}

func nestedArrayForeignModule() Module {
	m := foreignSwitchModule()
	m.Name = "nested_array_foreign"
	row := ArrayType(3, TypeU32)
	typ := ArrayType(2, row)
	contract := func(symbol string) *ForeignCPP {
		return &ForeignCPP{Header: "nested_arrays.hpp", Symbol: "nested_arrays::" + symbol, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Value-only fixed-array fixture; explicit noexcept signatures."}
	}
	m.Functions = append(m.Functions,
		Function{Name: "Make", Symbol: "nested_make", Result: typ, Parameters: []Value{{Name: "seed", Type: TypeU32}}, ForeignCPP: contract("make")},
		Function{Name: "Change", Symbol: "nested_change", Result: typ, Parameters: []Value{{Name: "a", Type: typ}, {Name: "bias", Type: TypeU32}}, ForeignCPP: contract("change")})
	seed := ownedVar("seed", TypeU32)
	a, b := ownedVar("a", typ), ownedVar("b", typ)
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", TypeU32, effectConstant(tag), value)
	}
	record := func(x, y Expression) Statement { return voidDiscard(ownedCall("v_record", TypeVoid, x, y)) }
	makeArray := func() Expression { return ownedCall("nested_make", typ, seed) }
	read := func(base Expression, r, c uint32) Expression {
		return nestedArrayRead(base, effectConstant(r), effectConstant(c))
	}
	indices := []Expression{probe(3, effectBinary("&", TypeU32, seed, effectConstant(1))), probe(4, effectBinary("%", TypeU32, seed, effectConstant(3)))}
	rhs := probe(5, seed)
	replacement := nestedArrayRead(ownedCall("nested_change", typ, a, probe(5, seed)), effectConstant(0))
	outer := probe(3, effectConstant(1))
	equal := effectBinary("==", TypeBool, makeArray(), makeArray())
	bodies := [][]Statement{
		{ownedDeclare("a", makeArray()), ownedDeclare("b", ownedCall("nested_change", typ, a, probe(3, seed))), record(read(a, 0, 1), read(b, 0, 1)), record(read(a, 1, 2), read(b, 1, 2))},
		{record(nestedArrayRead(makeArray(), indices...), probe(5, seed))},
		{ownedDeclare("a", makeArray()), {Op: "array-set", Name: "a", Type: typ, Indices: indices, Value: &rhs}, record(read(a, 0, 0), read(a, 1, 2))},
		{ownedDeclare("a", makeArray()), {Op: "array-update", Operator: "+", Name: "a", Type: typ, Indices: indices, Value: &rhs}, record(read(a, 0, 0), read(a, 1, 2))},
		{ownedDeclare("a", makeArray()), {Op: "array-set", Name: "a", Type: typ, Index: &outer, Value: &replacement}, record(read(a, 0, 1), read(a, 1, 1))},
		{{Op: "if", Condition: &equal, Then: []Statement{record(effectConstant(7), effectConstant(8))}}},
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, body := range bodies {
			cond := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	}
	return m
}

func TestNestedArrayForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, nestedArrayForeignModule(), "testdata/nested_arrays_foreign_oracle.go", 6, 9907, "testdata/nested_arrays.cpp")
}
