package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestForeignInOutSpans(t *testing.T) {
	count := 0
	for _, mode := range []string{"inout-span", "inout-span-fixed"} {
		for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeString, ArrayType(2, TypeU8), ArrayType(2, TypeString)} {
			for _, n := range []uint64{0, 3} {
				m := inoutModule("cpp", mode, ArrayType(n, element))
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(err)
				}
				d, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(d)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("span roundtrip", err)
				}
				cpp, err := EmitCPP(d)
				if err != nil {
					t.Fatal(err)
				}
				native, arg := cppForeignInOutSpan(d.Functions[1])
				for _, want := range []string{"#include <span>", "using kir_target_type = void (*)(" + native + ") noexcept;", cppType(m.Functions[1].Result) + " kir_inout = p0;", "kir_target(" + arg + ");", "return kir_inout;"} {
					if !strings.Contains(string(cpp), want) {
						t.Fatalf("%s %s missing %s", mode, element, want)
					}
				}
				count++
			}
		}
	}
	if count != 48 {
		t.Fatal(count)
	}
}

func TestForeignInOutSpanRejections(t *testing.T) {
	for _, mode := range []string{"inout-span", "inout-span-fixed"} {
		for _, edit := range []func(*Function){
			func(f *Function) { f.ForeignCPP.LanguageLinkage = "c" }, func(f *Function) { f.ForeignCPP.NoEscape = false },
			func(f *Function) { f.ForeignCPP.NoThrow = false }, func(f *Function) { f.ForeignCPP.Safety = "verified" },
			func(f *Function) { f.ForeignCPP.TrustReason = "" }, func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
			func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"const-span"} }, func(f *Function) { f.Result = ArrayType(2, TypeU8) },
			func(f *Function) { f.Parameters = nil }, func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
			func(f *Function) { f.ForeignCPP.OutputPassing = []string{"reference"} }, func(f *Function) { f.ForeignCPP.OutputFields = []string{"value"} },
			func(f *Function) { f.ForeignCPP.NativeArgumentOrder = []int{0, 1} },
		} {
			m := inoutModule("cpp", mode, ArrayType(3, TypeU8))
			edit(&m.Functions[1])
			if Validate(m) == nil {
				t.Fatal("accepted malformed span contract")
			}
		}
		for _, typ := range []Type{TypeU8, TypeString, ArrayType(4097, TypeU8), ArrayType(2, FunctionType(nil, TypeVoid)), ArrayType(2, RecordType([]RecordField{{"x", TypeU8}})), ArrayType(0, FunctionType(nil, TypeU8)), ArrayType(2049, ArrayType(2, TypeU8)), ArrayType(0, ArrayType(4097, TypeU8)), Type("array:1:array:1:array:1:array:1:array:1:array:1:array:1:array:1:array:1:u8")} {
			if Validate(inoutModule("cpp", mode, typ)) == nil {
				t.Fatal("unsupported span value", typ)
			}
		}
	}
	if cpp, err := EmitCPP(inoutModule("cpp", "inout-ref", TypeU8)); err != nil || bytes.Contains(cpp, []byte("#include <span>")) {
		t.Fatal("span dependency leaked")
	}
}

func TestForeignInOutSpanStorageLimits(t *testing.T) {
	for _, mode := range []string{"inout-span", "inout-span-fixed"} {
		for _, typ := range []Type{ArrayType(4096, TypeU8), ArrayType(2048, ArrayType(2, TypeString)), ArrayType(0, ArrayType(4096, TypeU8)), Type("array:1:array:1:array:1:array:1:array:1:array:1:array:1:array:1:u8")} {
			if err := Validate(inoutModule("cpp", mode, typ)); err != nil {
				t.Fatal("valid storage boundary", err)
			}
		}
	}
}
