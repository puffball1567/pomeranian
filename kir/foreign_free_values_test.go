package kir

import (
	"bytes"
	"testing"
)

func TestForeignFreeRvalueContracts(t *testing.T) {
	for _, typ := range []Type{TypeBool, TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64, TypeF32, TypeF64, NativeEnumType("native.hpp", "api::Mode", TypeU8), ArrayType(0, TypeI64), ArrayType(2, ArrayType(3, TypeU64)), ArrayType(0, TypeString), ArrayType(2, ArrayType(3, TypeString)), TypeString} {
		for _, mode := range []string{"rvalue-ref", "const-rvalue-ref"} {
			if typ == TypeString {
				mode = "string-" + mode
			}
			for _, resultMode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
				m := foreignModule()
				f := &m.Functions[1]
				f.Parameters = []Value{{Name: "arg", Type: typ}}
				f.Result = typ
				f.ForeignCPP.ParameterPassing = []string{mode}
				f.ForeignCPP.NoEscape = true
				f.ForeignCPP.ResultPassing = resultMode
				f.ForeignCPP.ResultLifetime = "until-copy"
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(typ, mode, resultMode, err)
				}
				n, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(n)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("free reference transport", err)
				}
				cpp, err := EmitCPP(n)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Contains(cpp, []byte("#include <utility>")) {
					t.Fatal("rvalue dependency missing")
				}
				if typ == TypeString && resultMode != "const-ref-copy" && !bytes.Contains(cpp, []byte("return std::string(native_string);")) {
					t.Fatal("free string reference may move global storage")
				}
			}
		}
	}
}
func TestForeignFreeRvalueGuards(t *testing.T) {
	for _, typ := range []Type{TypeString, TypeC64, ArrayType(4097, TypeString), ArrayType(4097, TypeU8), OwnedScalarType(TypeU64)} {
		m := foreignModule()
		f := &m.Functions[1]
		f.Parameters = []Value{{Name: "arg", Type: typ}}
		f.ForeignCPP.ParameterPassing = []string{"rvalue-ref"}
		f.ForeignCPP.NoEscape = true
		if Validate(m) == nil {
			t.Fatal("unsupported free rvalue", typ)
		}
	}
	for _, typ := range []Type{TypeVoid, TypeC64, ArrayType(4097, TypeString), OwnedScalarType(TypeU64)} {
		m := foreignModule()
		f := &m.Functions[1]
		f.Result = typ
		f.ForeignCPP.ResultPassing = "rvalue-ref-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
		if Validate(m) == nil {
			t.Fatal("unsupported free reference result", typ)
		}
	}
	m := foreignModule()
	f := &m.Functions[1]
	f.ForeignCPP.ParameterPassing = []string{"rvalue-ref", "value"}
	if Validate(m) == nil {
		t.Fatal("rvalue without nonescape")
	}
	f.ForeignCPP.NoEscape = true
	f.ForeignCPP.LanguageLinkage = "c"
	if Validate(m) == nil {
		t.Fatal("C linkage reference argument")
	}
}
