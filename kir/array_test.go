package kir

import (
	"bytes"
	"testing"
)

func scalarArrayModule() Module {
	typ := ArrayType(2, TypeU32)
	array := ownedVar("a", typ)
	index, value := effectConstant(1), effectConstant(42)
	read := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{array, index}}
	return Module{Version: Version, Name: "arrays", Entry: "kir_result", Functions: []Function{
		{Name: "Result", Symbol: "kir_result", ExportC: true, Result: TypeU32, Body: []Statement{
			{Op: "declare", Name: "a", Type: typ},
			{Op: "array-set", Name: "a", Type: typ, Index: &index, Value: &value},
			ownedReturn(effectBinary("+", TypeU32, read, Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{array, effectConstant(0)}})),
		}},
	}}
}

func TestArrayTypes(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		for _, size := range []uint64{0, 1, 17, 2147483647} {
			n, e, ok := ArrayInfo(ArrayType(size, element))
			if !ok || n != size || e != element {
				t.Fatalf("array shape lost: %d %s", size, element)
			}
		}
	}
	nested := ArrayType(2, ArrayType(3, TypeI16))
	if n, element, ok := ArrayInfo(nested); !ok || n != 2 || element != ArrayType(3, TypeI16) {
		t.Fatalf("nested array shape lost: %s", nested)
	}
	for _, typ := range []Type{"array:-1:u8", "array:01:u8", "array:+1:u8", "array:2147483648:u8", "array:1:owned:u8", "array:1:const-int", "array:1:void", "array:1:", "array:1", "array::u8"} {
		if _, _, ok := ArrayInfo(typ); ok {
			t.Fatalf("invalid array accepted: %s", typ)
		}
	}
}

func TestArrayRoundtripAndZeroInitialization(t *testing.T) {
	m := scalarArrayModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) || summary != other {
		t.Fatal("array roundtrip changed")
	}
	goCode, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedGo(t, goCode, "42")
	runGeneratedCPP(t, cpp, "42")
}

func TestArrayValidationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Module)
	}{
		{"missing index", func(m *Module) { m.Functions[0].Body[1].Index = nil }},
		{"missing value", func(m *Module) { m.Functions[0].Body[1].Value = nil }},
		{"unknown base", func(m *Module) { m.Functions[0].Body[1].Name = "missing" }},
		{"wrong base type", func(m *Module) { m.Functions[0].Body[1].Type = ArrayType(1, TypeU32) }},
		{"wrong value", func(m *Module) { v := effectBool(true); m.Functions[0].Body[1].Value = &v }},
		{"negative index", func(m *Module) {
			v := Expression{Op: "constant", Type: TypeI64, Value: "-1"}
			m.Functions[0].Body[1].Index = &v
		}},
		{"upper index", func(m *Module) { v := effectConstant(2); m.Functions[0].Body[1].Index = &v }},
		{"boolean index", func(m *Module) { v := effectBool(true); m.Functions[0].Body[1].Index = &v }},
		{"unrelated index", func(m *Module) { m.Functions[0].Body[0].Index = m.Functions[0].Body[1].Index }},
		{"short literal", func(m *Module) {
			v := Expression{Op: "array-new", Type: ArrayType(2, TypeU32), Arguments: []Expression{effectConstant(0)}}
			m.Functions[0].Body[0].Value = &v
		}},
		{"overflow element", func(m *Module) {
			v := Expression{Op: "array-new", Type: ArrayType(2, TypeU32), Arguments: []Expression{effectConstant(0), {Op: "constant", Type: TypeConstInt, Value: "4294967296"}}}
			m.Functions[0].Body[0].Value = &v
		}},
		{"C ABI array parameter", func(m *Module) { m.Functions[0].Parameters = []Value{{Name: "input", Type: ArrayType(2, TypeU32)}} }},
		{"C ABI array result", func(m *Module) {
			m.Functions[0].Result = ArrayType(2, TypeU32)
			m.Functions[0].Body[2] = ownedReturn(ownedVar("a", ArrayType(2, TypeU32)))
		}},
		{"read arity", func(m *Module) { m.Functions[0].Body[2].Value = &Expression{Op: "array-index", Type: TypeU32} }},
		{"read element mismatch", func(m *Module) {
			m.Functions[0].Body[2].Value = &Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("a", ArrayType(2, TypeU32)), effectBool(true)}}
		}},
		{"length operand", func(m *Module) {
			m.Functions[0].Body[2].Value = &Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{effectConstant(0)}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarArrayModule()
			tc.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid array accepted")
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid array encoded")
			}
			if _, err := EmitGo(m, "main"); err == nil {
				t.Fatal("invalid array emitted to Go")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("invalid array emitted to C++")
			}
		})
	}
}
