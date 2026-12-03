package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeTemplateModule(args []ForeignTemplateArgument) Module {
	m := nativeObjectModule()
	from := m.Functions[0].Result
	to := NativeObjectTemplateType("native_counter.hpp", "native_fixture::Counter", args)
	var expression func(*Expression)
	expression = func(e *Expression) {
		if e.Type == from {
			e.Type = to
		}
		for i := range e.Arguments {
			expression(&e.Arguments[i])
		}
	}
	var body func([]Statement)
	body = func(ss []Statement) {
		for i := range ss {
			s := &ss[i]
			if s.Type == from {
				s.Type = to
			}
			if s.Value != nil {
				expression(s.Value)
			}
			if s.Condition != nil {
				expression(s.Condition)
			}
			body(s.Body)
			body(s.Else)
		}
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Result == from {
			f.Result = to
		}
		for j := range f.Parameters {
			if f.Parameters[j].Type == from {
				f.Parameters[j].Type = to
			}
		}
		body(f.Body)
	}
	return m
}

func TestNativeClassTemplateTransport(t *testing.T) {
	args := []ForeignTemplateArgument{{Kind: "type", Type: TypeU16}, {Kind: "constant", Type: TypeU64, Value: "18446744073709551615"}, {Kind: "constant", Type: TypeI64, Value: "-9223372036854775808"}, {Kind: "constant", Type: TypeBool, Value: "true"}}
	m := nativeTemplateModule(args)
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("template identity lost", err)
	}
	cpp, err := EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"native_fixture::Counter<std::uint16_t, static_cast<std::uint64_t>(18446744073709551615ULL)", "static_cast<std::int64_t>((-9223372036854775807LL - 1LL))", "static_cast<bool>(true)", "::*)() const noexcept"} {
		if !bytes.Contains(cpp, []byte(s)) {
			t.Fatal("missing specialized native type", s)
		}
	}
	got, ok := NativeObjectTemplateInfo(n.Functions[0].Result)
	if !ok || len(got) != len(args) {
		t.Fatal("missing class arguments")
	}
	got[0].Type = TypeBool
	againArgs, _ := NativeObjectTemplateInfo(n.Functions[0].Result)
	if againArgs[0].Type != TypeU16 {
		t.Fatal("mutable identity metadata")
	}
	if _, err := EmitGo(n, "generated"); err == nil {
		t.Fatal("native class template escaped C++ profile")
	}
	if NativeObjectTemplateType("h.hpp", "Owner", nil) == NativeObjectType("h.hpp", "Owner") {
		t.Fatal("Owner<> collapsed into Owner")
	}
	cpp, err = EmitCPP(nativeTemplateModule(nil))
	if err != nil || !bytes.Contains(cpp, []byte("native_fixture::Counter<>")) {
		t.Fatal("empty specialization lost", err)
	}
}

func TestNativeClassTemplateGuards(t *testing.T) {
	for _, arg := range []ForeignTemplateArgument{{Kind: "type", Type: OwnedScalarType(TypeI64)}, {Kind: "type", Type: ParameterType("T")}, {Kind: "type", Type: DynamicArrayType(TypeI64)}, {Kind: "constant", Type: TypeU8, Value: "256"}, {Kind: "constant", Type: TypeI64, Value: "9223372036854775808"}, {Kind: "constant", Type: TypeU64, Value: "-1"}, {Kind: "constant", Type: TypeBool, Value: "1"}, {Kind: "constant", Type: TypeF32, Value: "1"}, {Kind: "type", Type: TypeI64, Value: "1"}, {Kind: "text", Type: TypeI64, Value: "x"}} {
		if err := Validate(nativeTemplateModule([]ForeignTemplateArgument{arg})); err == nil {
			t.Fatal("invalid class argument", arg)
		}
	}
	if isNativeObject(NativeObjectTemplateType("h.hpp", "Owner", make([]ForeignTemplateArgument, 17))) {
		t.Fatal("argument cap bypassed")
	}
	for _, typ := range []Type{`cpp-owned:{"header":"h.hpp","symbol":"Owner","templateSpecialization":null}`, `cpp-owned:{"header":"h.hpp","symbol":"Owner<int>"}`, `cpp-owned:{"header":"h.hpp","symbol":"Owner","templateSpecialization":[],"extra":0}`} {
		if isNativeObject(typ) {
			t.Fatal("noncanonical descriptor", typ)
		}
	}
	m := nativeTemplateModule([]ForeignTemplateArgument{{Kind: "type", Type: TypeI64}})
	m.Functions[0].ForeignCPP.TemplateArguments = []Type{TypeI64}
	if err := Validate(m); err == nil {
		t.Fatal("ambiguous object/operation specialization")
	}
}

func TestNativeClassTemplateHiddenProfiles(t *testing.T) {
	for _, typ := range []Type{TypeString, ArrayType(2, TypeString), ArrayType(2, TypeI64), TypeF32, NativeEnumType("modes.hpp", "api::Mode", TypeU8)} {
		m := nativeTemplateModule([]ForeignTemplateArgument{{Kind: "type", Type: typ}})
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if typeUsesStrings(typ) && !strings.Contains(string(cpp), "#include <string>") {
			t.Fatal("hidden string header lost")
		}
		if isArray(typ) && !strings.Contains(string(cpp), "#include <array>") {
			t.Fatal("hidden array header lost")
		}
		if typ == TypeF32 && !moduleUsesFloating(m) {
			t.Fatal("hidden floating profile lost")
		}
		if isNativeEnum(typ) && (!bytes.Contains(cpp, []byte("modes.hpp")) || !bytes.Contains(cpp, []byte("std::is_enum_v<api::Mode>"))) {
			t.Fatal("hidden enum contract lost")
		}
	}
}
