package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeEnumContainerShapes(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		e := NativeEnumType("enums.hpp", "api::Mode", base)
		callback := FunctionType([]Type{e}, e)
		packet := RecordType([]RecordField{{"items", DynamicArrayType(e)}, {"run", callback}, {"value", e}})
		for _, typ := range []Type{DynamicArrayType(e), MapType(TypeString, e), DynamicArrayType(packet), MapType(TypeI64, packet), DynamicArrayType(MapType(TypeBool, DynamicArrayType(e))), FunctionType([]Type{DynamicArrayType(e)}, MapType(TypeString, e))} {
			if !validFunctionType(typ, nil) || !genericCopyValueType(Function{}, typ) {
				t.Fatal("copyable enum container rejected", base, typ)
			}
			zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
			m := Module{Version: Version, Name: "enum_container", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Copy", Symbol: "copy", Parameters: []Value{{Name: "v", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("v", typ))}}, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(zero)}}}}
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
				t.Fatal("enum container transport", err)
			}
			cpp, err := EmitCPP(n)
			if err != nil || !strings.Contains(string(cpp), "std::underlying_type_t<api::Mode>") {
				t.Fatal("unused container lost enum guards", err)
			}
			if _, err = EmitGo(n, "generated"); err == nil {
				t.Fatal("native enum container lowered to Go")
			}
			m.Memory = ""
			if err = Validate(m); err == nil {
				t.Fatal("enum containers lost hosted profile")
			}
			if libraryValue(typ) || foreignValueType(typ) {
				t.Fatal("enum containers entered public/foreign value ABI")
			}
		}
		if _, _, ok := MapInfo(MapType(e, TypeI64)); !ok {
			t.Fatal("native enum map key rejected")
		}
		if _, ok := DynamicArrayInfo(Type(strings.Repeat("dynamic:", 34) + string(e))); ok {
			t.Fatal("enum leaf bypassed storage depth budget")
		}
	}
	for _, typ := range []Type{NativeObjectType("owner.hpp", "api::Owner"), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), TaskType(TypeI64)} {
		array := DynamicArrayType(typ)
		if genericCopyValueType(Function{}, array) {
			t.Fatal("capability admitted to copyable value containers", typ)
		}
		// Scalar Box arrays have their own move-only storage profile.
		if _, ok := DynamicArrayInfo(array); ok && !isOwnedArray(array) {
			t.Fatal("unmodeled capability storage admitted", typ)
		}
	}
}
