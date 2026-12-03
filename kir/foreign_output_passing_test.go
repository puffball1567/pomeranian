package kir

import (
	"bytes"
	"strings"
	"testing"
)

func mixedOutputModule(linkage, mode string, typ Type, n uint64) Module {
	m := outFieldsModule(linkage, mode, ArrayType(n, typ), TypeU32)
	m.Functions[1].ForeignCPP.OutputPassing = []string{"buffer", "pointer"}
	return m
}

func TestForeignOutputPassingContract(t *testing.T) {
	integers := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"out-fields", "out-fields-status"} {
			for _, typ := range integers {
				for _, n := range []uint64{0, 3, 4094} {
					m := mixedOutputModule(linkage, mode, typ, n)
					data, summary, err := Encode(m)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, other, err := Encode(decoded)
					if err != nil || summary != other || !bytes.Equal(data, again) {
						t.Fatal("output modes lost")
					}
					cpp, err := EmitCPP(decoded)
					if err != nil {
						t.Fatal(err)
					}
					pointer := "kir_output." + recordSlot(1) + ".data()"
					if n == 0 {
						pointer = "nullptr"
					}
					for _, part := range []string{"#include <cstddef>", cppType(typ) + "*, std::size_t, std::uint32_t*", pointer + ", kir_output." + recordSlot(1) + ".size(), &kir_output." + recordSlot(0)} {
						if !strings.Contains(string(cpp), part) {
							t.Fatalf("missing %s", part)
						}
					}
				}
			}
		}
	}
	for _, mode := range []string{"out-fields", "out-fields-status"} {
		for _, typ := range integers {
			for _, passing := range [][]string{{"reference", "pointer"}, {"reference", "reference"}} {
				m := outFieldsModule("cpp", mode, typ, TypeU32)
				m.Functions[1].ForeignCPP.OutputPassing = passing
				cpp, err := EmitCPP(m)
				if err != nil || !strings.Contains(string(cpp), cppType(typ)+"&") {
					t.Fatal("reference output", err)
				}
			}
		}
	}
	t.Log("96 mixed-buffer roundtrips and 32 scalar-reference emission combinations")
}

func TestForeignOutputPassingRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for name, edit := range map[string]func(*Function){
			"length":          func(f *Function) { f.ForeignCPP.OutputPassing = []string{"buffer"} },
			"unknown":         func(f *Function) { f.ForeignCPP.OutputPassing[0] = "span" },
			"empty mode":      func(f *Function) { f.ForeignCPP.OutputPassing[0] = "" },
			"array pointer":   func(f *Function) { f.ForeignCPP.OutputPassing[0] = "pointer" },
			"array reference": func(f *Function) { f.ForeignCPP.OutputPassing[0] = "reference" },
			"scalar buffer":   func(f *Function) { f.ForeignCPP.OutputPassing[1] = "buffer" },
			"nested buffer": func(f *Function) {
				f.Result = statusRecord(TypeI32, RecordType([]RecordField{{"alpha", TypeU32}, {"zeta", ArrayType(2, ArrayType(2, TypeU8))}}))
			},
			"bool buffer": func(f *Function) {
				f.Result = statusRecord(TypeI32, RecordType([]RecordField{{"alpha", TypeU32}, {"zeta", ArrayType(2, TypeBool)}}))
			},
			"shape budget": func(f *Function) {
				f.Result = statusRecord(TypeI32, RecordType([]RecordField{{"alpha", TypeU32}, {"zeta", ArrayType(4095, TypeU8)}}))
			},
			"oversized": func(f *Function) {
				f.Result = statusRecord(TypeI32, RecordType([]RecordField{{"alpha", TypeU32}, {"zeta", ArrayType(4097, TypeU8)}}))
			},
			"wrong mode": func(f *Function) {
				f.Result = TypeU8
				f.ForeignCPP.OutputFields = nil
				f.ForeignCPP.ResultPassing = "out-value"
			},
			"escaping": func(f *Function) { f.ForeignCPP.NoEscape = false },
		} {
			if linkage == "cpp" && name == "bool buffer" {
				continue
			}
			t.Run(linkage+"/"+name, func(t *testing.T) {
				m := mixedOutputModule(linkage, "out-fields-status", TypeU8, 3)
				edit(&m.Functions[1])
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("invalid output mode accepted")
				}
			})
		}
	}
	m := outFieldsModule("c", "out-fields", TypeU8, TypeU32)
	m.Functions[1].ForeignCPP.OutputPassing = []string{"reference", "pointer"}
	if _, err := EmitCPP(m); err == nil {
		t.Fatal("C reference accepted")
	}
	// Empty arrays consume one source storage unit each, even without elements.
	m = mixedOutputModule("cpp", "out-fields-status", TypeU8, 4094)
	m.Functions[1].Result = statusRecord(TypeI32, RecordType([]RecordField{{"alpha", ArrayType(0, TypeU8)}, {"zeta", ArrayType(4094, TypeU8)}}))
	m.Functions[1].ForeignCPP.OutputPassing = []string{"buffer", "buffer"}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	m.Functions[1].Result = statusRecord(TypeI32, RecordType([]RecordField{{"alpha", ArrayType(0, TypeU8)}, {"zeta", ArrayType(4095, TypeU8)}}))
	if _, err := EmitCPP(m); err == nil {
		t.Fatal("empty-buffer budget ignored")
	}
}
