package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeSnapshotArrayTypeBounds(t *testing.T) {
	enum := NativeEnumType("values.hpp", "api::Mode", TypeU8)
	for _, typ := range []Type{TypeBool, TypeI64, TypeF32, enum, ArrayType(0, TypeString), ArrayType(2, ArrayType(3, TypeString)), ArrayType(0, enum), ArrayType(4096, TypeU8), ArrayType(64, ArrayType(64, TypeF64)), ArrayType(0, ArrayType(4096, TypeI64))} {
		if !NativeSnapshotType(typ) {
			t.Fatal("valid native snapshot rejected", typ)
		}
	}
	for _, typ := range []Type{TypeString, ArrayType(4097, TypeString), ArrayType(4097, TypeU8), ArrayType(0, ArrayType(4096, ArrayType(4096, TypeU8))), ArrayType(65, ArrayType(64, TypeF64)), RecordType([]RecordField{{"x", TypeI64}}), Type("array:01:i64"), Type("array:-1:i64"), Type(strings.Repeat("array:1:", 10000) + "i64")} {
		if NativeSnapshotType(typ) {
			t.Fatal("invalid native snapshot accepted")
		}
	}
	typ := TypeI64
	for i := 0; i < 8; i++ {
		typ = ArrayType(1, typ)
	}
	if !NativeSnapshotType(typ) {
		t.Fatal("rank eight rejected")
	}
	if NativeSnapshotType(ArrayType(1, typ)) {
		t.Fatal("rank nine accepted")
	}
}

func TestNativeArrayValueContracts(t *testing.T) {
	enum := NativeEnumType("native_counter.hpp", "native_fixture::Mode", TypeU8)
	for _, typ := range []Type{ArrayType(0, TypeI64), ArrayType(4, TypeF32), ArrayType(3, enum), ArrayType(2, ArrayType(3, TypeU64))} {
		for _, mode := range []string{"", "const-ref-copy", "ref-copy", "const-rvalue-ref-copy", "rvalue-ref-copy"} {
			m := nativeObjectModule()
			f := &m.Functions[1]
			f.Result = typ
			f.ForeignCPP.ResultPassing = mode
			f.ForeignCPP.ResultLifetime, _ = NativeReferenceResultLifetime(mode)
			m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
			b, _, err := Encode(m)
			if err != nil {
				t.Fatal(typ, mode, err)
			}
			round, err := Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(round)
			if err != nil || !bytes.Equal(b, again) {
				t.Fatal("native array transport", err)
			}
			if _, err = EmitCPP(round); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestNativeArrayParameterContracts(t *testing.T) {
	for _, typ := range []Type{ArrayType(0, TypeI64), ArrayType(3, TypeF64), ArrayType(2, ArrayType(3, TypeU8))} {
		for _, mode := range []string{"value", "const-ref"} {
			m := nativeObjectModule()
			f := &m.Functions[1]
			f.Parameters = append(f.Parameters, Value{Name: "input", Type: typ})
			m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
			f.ForeignCPP.ParameterPassing = []string{"receiver", mode}
			cpp, err := EmitCPP(m)
			if err != nil {
				t.Fatal(typ, mode, err)
			}
			want := cppType(typ)
			if mode == "const-ref" {
				want = "const " + want + "&"
			}
			if !bytes.Contains(cpp, []byte("::*)("+want+")")) {
				t.Fatal("native array argument signature lost", typ, mode)
			}
		}
	}
}
