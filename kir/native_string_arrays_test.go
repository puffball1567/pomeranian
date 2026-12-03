package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeStringArrayContracts(t *testing.T) {
	for _, typ := range []Type{ArrayType(0, TypeString), ArrayType(3, TypeString), ArrayType(2, ArrayType(2, TypeString))} {
		for _, argument := range []string{"value", "const-ref", "rvalue-ref", "const-rvalue-ref"} {
			for _, result := range []string{"", "ref-copy", "const-ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
				for _, free := range []bool{false, true} {
					m := nativeScalarModule(typ)
					f := &m.Functions[1]
					f.ForeignCPP.ResultPassing = result
					f.ForeignCPP.ResultLifetime, _ = NativeReferenceResultLifetime(result)
					m.Functions[0].ForeignCPP.ParameterPassing = []string{argument}
					m.Functions[2].ForeignCPP.ParameterPassing = []string{"receiver", argument}
					if free {
						f.ForeignCPP.ObjectOperation = "function"
						f.ForeignCPP.Symbol = "native_fixture::strings"
						f.ForeignCPP.ParameterPassing = []string{"const-ref"}
					}
					data, _, err := Encode(m)
					if err != nil {
						t.Fatal(typ, argument, result, free, err)
					}
					n, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, _, err := Encode(n)
					if err != nil || !bytes.Equal(data, again) {
						t.Fatal("owning array transport", err)
					}
					cpp, err := EmitCPP(n)
					if err != nil {
						t.Fatal(err)
					}
					if argument == "value" && !strings.Contains(string(cpp), "std::is_nothrow_constructible_v<native_fixture::Counter, "+cppType(typ)+"&&>") {
						t.Fatal("value constructor did not transfer its owning snapshot", typ)
					}
					if result != "" && !strings.Contains(string(cpp), "return "+cppType(typ)+"(native_strings);") {
						t.Fatal("reference projection could move native string storage", typ, result, free)
					}
				}
			}
		}
	}
}

func TestNativeStringArrayLimits(t *testing.T) {
	for _, typ := range []Type{ArrayType(4096, TypeString), ArrayType(64, ArrayType(64, TypeString)), ArrayType(0, ArrayType(4096, TypeString))} {
		if !nativeStringArrayType(typ) {
			t.Fatal("bounded owning array rejected", typ)
		}
	}
	for _, typ := range []Type{TypeString, ArrayType(4097, TypeString), ArrayType(65, ArrayType(64, TypeString)), ArrayType(0, ArrayType(4097, TypeString)), ArrayType(1, DynamicArrayType(TypeString)), ArrayType(1, OwnedScalarType(TypeU8))} {
		if nativeStringArrayType(typ) {
			t.Fatal("unsupported owning array accepted", typ)
		}
	}
}
