package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeEnumModule(underlying Type) Module {
	t := NativeEnumType("enums.hpp", "native::Mode", underlying)
	v := Expression{Op: "enum-from-value", Type: t, Arguments: []Expression{{Op: "constant", Type: underlying, Value: "1"}}}
	r := Expression{Op: "enum-value", Type: underlying, Arguments: []Expression{ownedVar("mode", t)}}
	return Module{Version: Version, Name: "enums", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Value", Symbol: "value", Parameters: []Value{{Name: "mode", Type: t}}, Result: underlying, Body: []Statement{ownedReturn(r)}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("mode", v), ownedDiscard(ownedCall("value", underlying, ownedVar("mode", t))), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}},
	}}
}

func TestNativeEnumTransportAndProfiles(t *testing.T) {
	for _, u := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		m := nativeEnumModule(u)
		b, _, err := Encode(m)
		if err != nil {
			t.Fatal(u, err)
		}
		n, err := Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(b, again) {
			t.Fatal("enum transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cpp), "std::underlying_type_t<native::Mode>") || !strings.Contains(string(cpp), "static_cast<native::Mode>") {
			t.Fatal("native identity or representation guard missing")
		}
		if _, err = EmitGo(n, "sample"); err == nil {
			t.Fatal("native enums escaped into Go output")
		}
	}
}

func TestNativeEnumRejections(t *testing.T) {
	for _, bad := range []Type{NativeEnumType("../bad.hpp", "native::Mode", TypeU8), NativeEnumType("enums.hpp", "native::Mode<float>", TypeU8), NativeEnumType("enums.hpp", "native::Mode", TypeBool), NativeEnumType("enums.hpp", "native::Mode", TypeF64)} {
		if isNativeEnum(bad) {
			t.Fatal("invalid native enum identity", bad)
		}
	}
	m := nativeEnumModule(TypeU8)
	v := m.Functions[1].Body[0].Value
	for _, bad := range []Expression{
		{Op: "enum-from-value", Type: v.Type, Arguments: []Expression{{Op: "constant", Type: TypeU16, Value: "1"}}},
		{Op: "enum-value", Type: TypeU16, Arguments: []Expression{*v}},
		{Op: "enum-from-value", Type: v.Type, Name: "unrelated", Arguments: v.Arguments},
	} {
		m := nativeEnumModule(TypeU8)
		m.Functions[1].Body[0].Value = &bad
		if Validate(m) == nil {
			t.Fatal("bad native enum conversion accepted")
		}
	}
	a := NativeEnumType("enums.hpp", "native::A", TypeU8)
	b := NativeEnumType("enums.hpp", "native::B", TypeU8)
	for _, op := range []string{"==", "!=", "<", "+", "&"} {
		if validBinary(Expression{Op: "binary", Type: TypeBool, Operator: op, Arguments: []Expression{ownedVar("a", a), ownedVar("b", b)}}) {
			t.Fatal("different enums conflated", op)
		}
	}
	m.Functions[0].ExportC = true
	if Validate(m) == nil {
		t.Fatal("native enum crossed C ABI without representation contract")
	}
}

func TestNativeEnumMemberContract(t *testing.T) {
	m := nativeEnumModule(TypeU8)
	typ := m.Functions[0].Parameters[0].Type
	f := Function{Name: "Ready", Symbol: "ready", Result: typ, ForeignCPP: &ForeignCPP{Header: "enums.hpp", Symbol: "native::Mode::Ready", ResultPassing: "enum-member", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "Reviewed named enum member."}}
	m.Functions = append(m.Functions, f)
	if Validate(m) != nil {
		t.Fatal(Validate(m))
	}
	for _, change := range []func(*Function){func(f *Function) { f.ForeignCPP.Symbol = "native::Other::Ready" }, func(f *Function) { f.Parameters = []Value{{Name: "x", Type: TypeU8}} }, func(f *Function) { f.ForeignCPP.NoEscape = true }, func(f *Function) { f.ForeignCPP.Effects = "stateful" }} {
		bad := f
		c := *f.ForeignCPP
		bad.ForeignCPP = &c
		change(&bad)
		n := nativeEnumModule(TypeU8)
		n.Functions = append(n.Functions, bad)
		if Validate(n) == nil {
			t.Fatal("invalid enum-member contract")
		}
	}
}

func TestNativeEnumAggregateStorage(t *testing.T) {
	m := nativeEnumModule(TypeU8)
	enum := m.Functions[0].Parameters[0].Type
	value := *m.Functions[1].Body[0].Value
	array := ArrayType(2, enum)
	record := RecordType([]RecordField{{Name: "mode", Type: enum}, {Name: "items", Type: array}})
	if !isArray(array) || !isRecord(record) || !comparableValueType(array) || !comparableValueType(record) || !genericCopyValueType(Function{}, record) {
		t.Fatal("native enum value storage lost its copy/comparison proof")
	}
	items := Expression{Op: "array-new", Type: array, Arguments: []Expression{value, value}}
	packet := Expression{Op: "record-new", Type: record, Fields: []string{"mode", "items"}, Arguments: []Expression{value, items}}
	m.Functions[1].Body = append([]Statement{ownedDeclare("packet", packet)}, m.Functions[1].Body...)
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Index(cpp, []byte(`#include "enums.hpp"`)) > bytes.Index(cpp, []byte("namespace kir_records")) {
		t.Fatal("enum header must precede record storage declarations")
	}
}

func TestNativeEnumReflexiveComparisons(t *testing.T) {
	typ := NativeEnumType("enums.hpp", "native::Mode", TypeU8)
	for _, op := range []string{"==", "!=", "<", "<=", ">", ">="} {
		e := Expression{Op: "binary", Type: TypeBool, Operator: op, Arguments: []Expression{ownedVar("mode", typ), ownedVar("mode", typ)}}
		cpp, err := emitCPPExpression(e, map[string]string{"mode": "value"}, nil)
		if err != nil || !strings.Contains(cpp, "static_cast<void>(value)") {
			t.Fatal("reflexive enum comparison must retain its syntactic use without a tautological-compare warning", op, cpp, err)
		}
		want := "false"
		if op == "==" || op == "<=" || op == ">=" {
			want = "true"
		}
		if !strings.Contains(cpp, want) {
			t.Fatal("incorrect reflexive enum comparison", op, cpp)
		}
	}
}
