package kir

import (
	"bytes"
	"testing"
)

func TestNativeSnapshotRvalueArguments(t *testing.T) {
	enumeration := NativeEnumType("native_counter.hpp", "native_fixture::Mode", TypeU8)
	types := []Type{TypeBool, TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64, TypeF32, TypeF64, enumeration, ArrayType(0, TypeString), ArrayType(2, ArrayType(3, TypeString)), ArrayType(0, TypeI64), ArrayType(3, TypeF64), ArrayType(2, ArrayType(3, enumeration))}
	for _, typ := range types {
		for _, mode := range []string{"rvalue-ref", "const-rvalue-ref"} {
			m := nativeScalarModule(typ)
			m.Functions[0].ForeignCPP.ParameterPassing = []string{mode}
			m.Functions[2].ForeignCPP.ParameterPassing = []string{"receiver", mode}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(typ, mode, err)
			}
			round, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(round)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("snapshot argument transport", err)
			}
			cpp, err := EmitCPP(round)
			if err != nil {
				t.Fatal(err)
			}
			typCPP := cppType(typ) + "&&"
			expr := "std::move(p1)"
			if mode == "const-rvalue-ref" {
				typCPP = "const " + typCPP
				expr = "static_cast<" + typCPP + ">(std::move(p1))"
			}
			if !bytes.Contains(cpp, []byte("::*)("+typCPP+")")) || !bytes.Contains(cpp, []byte(expr)) {
				t.Fatal("native rvalue category lost", typ, mode)
			}
			for _, f := range InferOwnership(round).Functions {
				for _, p := range f.Parameters {
					if NativeSnapshotType(p.Type) && p.Ownership != OwnershipValue {
						t.Fatal("snapshot became source-consuming", p)
					}
				}
			}
		}
	}
}

func TestNativeSnapshotRvalueGuards(t *testing.T) {
	for _, typ := range []Type{TypeString, TypeC64, ArrayType(4097, TypeString), ArrayType(4097, TypeU8), ScalarRefType(TypeI64), OwnedScalarType(TypeI64)} {
		for _, mode := range []string{"rvalue-ref", "const-rvalue-ref"} {
			m := nativeScalarModule(typ)
			m.Functions[0].ForeignCPP.ParameterPassing = []string{mode}
			if Validate(m) == nil {
				t.Fatal("unsupported rvalue snapshot", typ, mode)
			}
		}
	}
	for _, mode := range []string{"rvalue-ref", "const-rvalue-ref"} {
		m := nativeScalarModule(ArrayType(3, TypeI64))
		m.Functions[2].ForeignCPP.ParameterPassing = []string{"receiver", mode}
		m.Functions[2].Parameters[1].Ownership = OwnershipConsume
		if Validate(m) == nil {
			t.Fatal("source snapshot consumption accepted")
		}
		m = nativeScalarModule(TypeI64)
		m.Functions[0].ForeignCPP.ParameterPassing = []string{mode}
		m.Functions[0].ForeignCPP.NoEscape = false
		if Validate(m) == nil {
			t.Fatal("escaping snapshot reference accepted")
		}
	}
}
