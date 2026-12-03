package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeObjectEnumSignatures(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		typ := NativeEnumType("enums.hpp", "api::Mode", base)
		m := nativeScalarModule(typ)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(base, err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("enum owner signature transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range []string{"static_cast<const api::Mode&>(p0)", "api::Mode (native_fixture::Counter::*)() const noexcept", "const api::Mode&) noexcept", "std::underlying_type_t<api::Mode>"} {
			if !strings.Contains(string(cpp), text) {
				t.Fatal("missing enum signature or representation guard", base, text)
			}
		}
		if _, err = EmitGo(n, "generated"); err == nil {
			t.Fatal("native enum owner lowered to Go")
		}
	}
}

func nativeEnumSwitchModule(base Type) Module {
	typ := NativeEnumType("enums.hpp", "api::Mode", base)
	value := Expression{Op: "variable", Name: "mode", Type: typ}
	label := Expression{Op: "enum-from-value", Type: typ, Arguments: []Expression{{Op: "constant", Type: base, Value: "1"}}}
	choose := Function{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "mode", Type: typ}}, Result: TypeI64, Body: []Statement{{Op: "switch", Value: &value, Cases: []SwitchCase{{Values: []Expression{label}, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}}, {Default: true, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}}}
	return Module{Version: Version, Name: "enum_switch", Memory: MemoryHosted, Entry: "entry", Functions: []Function{choose, {Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
}

func TestNativeEnumSwitch(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		m := nativeEnumSwitchModule(base)
		b, _, err := Encode(m)
		if err != nil {
			t.Fatal(base, err)
		}
		n, err := Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(b, again) {
			t.Fatal("enum switch transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cpp), "const api::Mode kir_switch_value") || !strings.Contains(string(cpp), "switch (kir_switch_case") {
			t.Fatal("enum dispatch lost its typed snapshot")
		}
		for _, bad := range []Expression{{Op: "constant", Type: base, Value: "1"}, {Op: "enum-from-value", Type: NativeEnumType("enums.hpp", "api::Other", base), Arguments: []Expression{{Op: "constant", Type: base, Value: "1"}}}} {
			native := nativeEnumSwitchModule(base)
			native.Functions[0].Body[0].Cases[0].Values = []Expression{bad}
			if err = Validate(native); err == nil {
				t.Fatal("enum switch admitted another identity", base)
			}
		}
	}
}
