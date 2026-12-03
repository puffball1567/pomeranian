package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeEnumMapKeyShapes(t *testing.T) {
	if MapType(TypeI64, TypeString) != "map:i64:string" {
		t.Fatal("legacy map encoding changed")
	}
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		e := NativeEnumType("keys.hpp", "api::Mode", base)
		for _, value := range []Type{TypeBool, TypeString, e, DynamicArrayType(TypeString), MapType(e, TypeBool)} {
			typ := MapType(e, value)
			k, v, ok := MapInfo(typ)
			if !ok || k != e || v != value {
				t.Fatal("enum map framing", typ, k, v, ok)
			}
			for _, storage := range []Type{typ, DynamicArrayType(typ), MapType(TypeString, typ), FunctionType([]Type{typ}, typ)} {
				m := Module{Version: Version, Name: "enum_key", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Copy", Symbol: "copy", Parameters: []Value{{Name: "v", Type: storage}}, Result: storage, Body: []Statement{ownedReturn(ownedVar("v", storage))}}, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}}}}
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
					t.Fatal("unstable map transport", err)
				}
				cpp, err := EmitCPP(n)
				if err != nil || !strings.Contains(string(cpp), "kir_enum_map_hash<api::Mode>") || !strings.Contains(string(cpp), "std::underlying_type_t<api::Mode>") {
					t.Fatal("key-only enum guards or map policy missing", err)
				}
				if !typeUses(storage, isNativeEnum) || libraryValue(storage) || foreignValueType(storage) {
					t.Fatal("key type profile lost", storage)
				}
				if _, err = EmitGo(n, "keys"); err == nil {
					t.Fatal("native map keys reached retained Go")
				}
				m.Memory = ""
				if Validate(m) == nil {
					t.Fatal("key-only map lost hosted requirement")
				}
			}
		}
		deep := e
		for i := 0; i < 35; i++ {
			deep = MapType(e, deep)
		}
		if _, _, ok := MapInfo(deep); ok {
			t.Fatal("enum keys reset storage depth budget")
		}
		for _, bad := range []string{"map:" + string(e), "map:" + string(e) + "junk:u64", "map:" + string(e) + "::u64", "map:" + string(e) + ":", "map:cpp-enum: " + strings.TrimPrefix(string(e), "cpp-enum:") + ":bool", strings.Replace("map:"+string(e)+":bool", `"underlying":`, `"extra":{},"underlying":`, 1)} {
			if _, _, ok := MapInfo(Type(bad)); ok {
				t.Fatal("malformed enum map accepted", bad)
			}
		}
	}
	for _, key := range []Type{TypeF32, TypeF64, TypeC64, ArrayType(1, TypeI64), RecordType([]RecordField{{"x", TypeI64}}), OwnedScalarType(TypeI64), NativeObjectType("keys.hpp", "api::Owner"), FunctionType(nil, TypeI64)} {
		if _, _, ok := MapInfo(MapType(key, TypeI64)); ok {
			t.Fatal("unsupported map key accepted", key)
		}
	}
}
