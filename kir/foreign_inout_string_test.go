package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestForeignInOutOwnedStrings(t *testing.T) {
	for _, shape := range []struct {
		mode, native string
		typ          Type
	}{
		{"inout-ref", "std::string&", TypeString},
		{"inout-array-ref", "std::array<std::string, 0>&", ArrayType(0, TypeString)},
		{"inout-array-ref", "std::array<std::string, 3>&", ArrayType(3, TypeString)},
		{"inout-array-ref", "std::array<std::string, 4096>&", ArrayType(4096, TypeString)},
	} {
		m := inoutModule("cpp", shape.mode, shape.typ)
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
			t.Fatal("inout string roundtrip", err)
		}
		cpp, err := EmitCPP(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"#include <string>", "using kir_target_type = void (*)(" + shape.native + ")", cppType(shape.typ) + " kir_inout = p0;", "kir_target(kir_inout);", "return kir_inout;"} {
			if !strings.Contains(string(cpp), want) {
				t.Fatalf("%s/%s missing %s", shape.mode, shape.typ, want)
			}
		}
	}
}

func TestForeignInOutOwnedStringRejections(t *testing.T) {
	for _, mode := range []string{"inout-ref", "inout-array-ref"} {
		typ := TypeString
		if mode == "inout-array-ref" {
			typ = ArrayType(3, TypeString)
		}
		if Validate(inoutModule("c", mode, typ)) == nil {
			t.Fatal("C string reference accepted")
		}
		for name, edit := range map[string]func(*Function){
			"missing noescape": func(f *Function) { f.ForeignCPP.NoEscape = false },
			"wrong lifetime":   func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
			"wrong passing":    func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"string-const-ref"} },
			"wrong result":     func(f *Function) { f.Result = TypeU8 },
			"throwing":         func(f *Function) { f.ForeignCPP.NoThrow = false },
		} {
			m := inoutModule("cpp", mode, typ)
			edit(&m.Functions[1])
			if Validate(m) == nil {
				t.Fatalf("accepted %s/%s", mode, name)
			}
		}
	}
	for _, mode := range []string{"inout-value", "inout-buffer", "inout-buffer-uncounted"} {
		typ := TypeString
		if mode != "inout-value" {
			typ = ArrayType(3, TypeString)
		}
		if Validate(inoutModule("cpp", mode, typ)) == nil {
			t.Fatal("string admitted through pointer mode")
		}
	}
	for _, typ := range []Type{ArrayType(4097, TypeString), ArrayType(2, ArrayType(2, TypeString))} {
		if Validate(inoutModule("cpp", "inout-array-ref", typ)) == nil {
			t.Fatal("invalid string array reference accepted")
		}
	}
}
