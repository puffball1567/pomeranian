package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeEnumCallbackShapes(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		typ := NativeEnumType("modes.hpp", "app::Mode", base)
		callback := FunctionType([]Type{typ}, typ)
		if _, _, ok := FunctionInfo(callback); !ok {
			t.Fatal("enum callback shape rejected", base)
		}
		if libraryValue(callback) || foreignValueType(callback) {
			t.Fatal("private enum callback entered public/foreign ABI", base)
		}
		for _, bad := range []Type{NativeObjectType("modes.hpp", "app::Owner"), OwnedScalarType(TypeI64), ScalarRefType(TypeI64)} {
			if _, _, ok := FunctionInfo(FunctionType([]Type{bad}, typ)); ok {
				t.Fatal("resource/lifetime callback shape admitted", bad)
			}
		}
		identity := Function{Name: "Identity", Symbol: "identity", Parameters: []Value{{Name: "value", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("value", typ))}}
		forward := Function{Name: "Forward", Symbol: "forward", Parameters: []Value{{Name: "callback", Type: callback}}, Result: callback, Body: []Statement{ownedReturn(ownedVar("callback", callback))}}
		m := Module{Version: Version, Name: "enum_callbacks", Memory: MemoryHosted, Entry: "entry", Functions: []Function{identity, forward, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
		b, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		n, err := Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(b, again) {
			t.Fatal("enum callback transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"std::add_pointer_t<app::Mode(app::Mode) noexcept>", "#include \"modes.hpp\"", "std::underlying_type_t<app::Mode>"} {
			if !strings.Contains(string(cpp), want) {
				t.Fatal("enum callback lost native signature or guards", want)
			}
		}
		if _, err = EmitGo(n, "generated"); err == nil {
			t.Fatal("native enum callback lowered to Go")
		}
		// An otherwise-unused callback signature must still retain native guards.
		m.Functions = m.Functions[1:]
		cpp, err = EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "std::underlying_type_t<app::Mode>") {
			t.Fatal("callback-only enum profile lost", err)
		}
	}
}
