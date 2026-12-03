package kir

import (
	"bytes"
	"testing"
)

func TestForeignArrayTemplateContract(t *testing.T) {
	for _, structured := range []bool{false, true} {
		m := foreignModule()
		typ := ArrayType(2, ArrayType(0, TypeU32))
		f := m.Functions[1].ForeignCPP
		if structured {
			f.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: typ}}
		} else {
			f.TemplateArguments = []Type{typ}
		}
		data, summary, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, other, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) || summary != other {
			t.Fatal("array template lost")
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !bytes.Contains(cpp, []byte("#include <array>")) || !bytes.Contains(cpp, []byte("mix<std::array<std::array<std::uint32_t, 0>, 2>>")) {
			t.Fatalf("array-only template dependency: %v", err)
		}
	}
	typ := TypeU8
	for i := 0; i < 8; i++ {
		typ = ArrayType(1, typ)
	}
	if !foreignTemplateType(typ) || foreignTemplateType(ArrayType(1, typ)) {
		t.Fatal("template rank bound")
	}
	for _, typ := range []Type{"array:01:u64", "array:2147483648:u64", ArrayType(1, TypeVoid), ArrayType(1, OwnedScalarType(TypeU32))} {
		if foreignTemplateType(typ) {
			t.Fatal("invalid array template type")
		}
	}
}

func TestForeignFixedSpanContract(t *testing.T) {
	m := spanModule()
	for i := range m.Functions {
		if f := m.Functions[i].ForeignCPP; f != nil && len(f.ParameterPassing) > 0 {
			f.ParameterPassing[0] = "const-span-fixed"
		}
	}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("std::span<const std::array<std::uint32_t, 3>, 2>(p0)")) {
		t.Fatalf("fixed span: %v", err)
	}
	for i := range m.Functions {
		if f := m.Functions[i].ForeignCPP; f != nil && len(f.ParameterPassing) > 0 {
			f.NoEscape = false
		}
	}
	if err := Validate(m); err == nil {
		t.Fatal("escaping fixed span")
	}
	scalar := foreignModule()
	scalar.Functions[1].ForeignCPP.ParameterPassing = []string{"const-span-fixed", "value"}
	scalar.Functions[1].ForeignCPP.NoEscape = true
	if err := Validate(scalar); err == nil {
		t.Fatal("scalar fixed span")
	}
}
