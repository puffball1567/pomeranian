package kir

import (
	"bytes"
	"strings"
	"testing"
)

func pointerParameterModule(linkage, mode string, typ Type) Module {
	m := foreignModule()
	f := &m.Functions[1]
	f.Parameters = []Value{{Name: "input", Type: typ}}
	f.ForeignCPP.Header = "pointer_input.h"
	f.ForeignCPP.Symbol = "read_input"
	f.ForeignCPP.LanguageLinkage = linkage
	f.ForeignCPP.ParameterPassing = []string{mode}
	f.ForeignCPP.NoEscape = true
	return m
}

func TestForeignPointerParameterContracts(t *testing.T) {
	count := 0
	for _, linkage := range []string{"c", "cpp"} {
		for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			for _, shape := range []struct {
				mode     string
				typ      Type
				argument string
			}{
				{"value-const-pointer", element, "&p0"},
				{"optional-value-const-pointer", pointerOptionType(element), "(p0.F0 ? &p0.F1 : nullptr)"},
				{"array-const-pointer", ArrayType(0, element), "nullptr"},
				{"array-const-pointer", ArrayType(3, element), "p0.data()"},
				{"array-const-pointer", ArrayType(4096, element), "p0.data()"},
			} {
				m := pointerParameterModule(linkage, shape.mode, shape.typ)
				data, summary, err := Encode(m)
				if err != nil {
					t.Fatal(err)
				}
				d, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, other, err := Encode(d)
				if err != nil || summary != other || !bytes.Equal(data, again) {
					t.Fatal("pointer input roundtrip", err)
				}
				cpp, err := EmitCPP(d)
				if err != nil || !strings.Contains(string(cpp), "(*)(const "+cppType(element)+"*)") || !strings.Contains(string(cpp), "kir_target("+shape.argument+")") {
					t.Fatal("pointer input signature/argument", err)
				}
				count++
			}
		}
	}
	if count != 80 {
		t.Fatal(count)
	}
	t.Log("80 pointer input contracts roundtrip and emit exact signatures")
}

func TestForeignPointerParameterRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"value-const-pointer", "optional-value-const-pointer", "array-const-pointer"} {
			for _, bad := range []Type{TypeBool, TypeString, ArrayType(2, TypeBool), ArrayType(2, ArrayType(2, TypeU8)), ArrayType(4097, TypeU8), RecordType([]RecordField{{"value", TypeU8}})} {
				if Validate(pointerParameterModule(linkage, mode, bad)) == nil {
					t.Fatalf("accepted %s/%s/%s", linkage, mode, bad)
				}
			}
			typ := TypeU8
			if mode == "array-const-pointer" {
				typ = ArrayType(3, TypeU8)
			}
			if mode == "optional-value-const-pointer" {
				typ = pointerOptionType(TypeU8)
			}
			m := pointerParameterModule(linkage, mode, typ)
			m.Functions[1].ForeignCPP.NoEscape = false
			if Validate(m) == nil {
				t.Fatal("missing noEscape accepted")
			}
			m.Functions[1].ForeignCPP.NoEscape = true
			m.Functions[1].Parameters[0].Ownership = OwnershipBorrow
			if Validate(m) == nil {
				t.Fatal("caller storage borrow accepted")
			}
		}
		for _, bad := range []Type{
			TypeU8, pointerOptionType(TypeBool), pointerOptionType(ArrayType(1, TypeU8)),
			RecordType([]RecordField{{"present", TypeU8}, {"value", TypeU8}}),
			RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeU8}}),
			RecordType([]RecordField{{"present", TypeBool}, {"value", TypeU8}, {"extra", TypeU8}}),
		} {
			if Validate(pointerParameterModule(linkage, "optional-value-const-pointer", bad)) == nil {
				t.Fatal("malformed optional input accepted")
			}
		}
	}
}

func TestForeignPointerParameterResultComposition(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		m := pointerParameterModule(linkage, "optional-value-const-pointer", pointerOptionType(TypeU16))
		f := &m.Functions[1]
		f.Result = pointerOptionType(TypeU16)
		f.ForeignCPP.ResultPassing = "optional-value-const-pointer-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
		cpp, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "const auto kir_pointer = kir_target((p0.F0 ? &p0.F1 : nullptr));") {
			t.Fatal("input snapshot result copy", err)
		}
		f.Result = TypeU16
		f.ForeignCPP.ResultPassing = "out-value"
		f.ForeignCPP.ResultLifetime = ""
		f.ForeignCPP.NativeArgumentOrder = []int{1, 0}
		cpp, err = EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "(*)(std::uint16_t*, const std::uint16_t*)") {
			t.Fatal("output-first pointer input", err)
		}
	}
}
