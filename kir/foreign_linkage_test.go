package kir

import (
	"bytes"
	"strings"
	"testing"
)

func cLinkageModule() Module {
	m := foreignModule()
	f := &m.Functions[1]
	f.ForeignCPP.Header = "plain.h"
	f.ForeignCPP.Symbol = "c_mix"
	f.ForeignCPP.LanguageLinkage = "c"
	return m
}

func TestForeignCLinkage(t *testing.T) {
	m := cLinkageModule()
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
		t.Fatal("C linkage lost in roundtrip")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"extern \"C\" {\n#include \"plain.h\"\n}", "(*)(std::int8_t, std::int8_t);", "&::c_mix", "(*)(std::uint32_t, std::uint32_t) noexcept;"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	m.Functions[1].ForeignCPP.LanguageLinkage = "cpp"
	changed, _, err := Encode(m)
	if err != nil || bytes.Equal(changed, data) {
		t.Fatal("linkage absent from serialized contract")
	}
	for _, mode := range []string{"string-buffer", "c-string", "const-buffer"} {
		m := cLinkageModule()
		f := &m.Functions[1]
		f.Parameters = []Value{{Name: "a", Type: TypeString}}
		if mode == "const-buffer" {
			f.Parameters[0].Type = ArrayType(0, TypeU8)
		}
		f.ForeignCPP.ParameterPassing = []string{mode}
		f.ForeignCPP.NoEscape = true
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		f.ForeignCPP.NoEscape = false
		if err := Validate(m); err == nil {
			t.Fatal("escaping C buffer accepted")
		}
	}
}

func TestForeignCLinkageRejections(t *testing.T) {
	for name, edit := range map[string]func(*Function){
		"unknown linkage": func(f *Function) { f.ForeignCPP.LanguageLinkage = "rust" },
		"namespace":       func(f *Function) { f.ForeignCPP.Symbol = "ns::f" },
		"template":        func(f *Function) { f.ForeignCPP.TemplateArguments = []Type{TypeU8} },
		"specialization": func(f *Function) {
			f.ForeignCPP.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: TypeU8}}
		},
		"array result": func(f *Function) { f.Result = ArrayType(2, TypeU8) },
		"bool result":  func(f *Function) { f.Result = TypeBool },
		"result reference": func(f *Function) {
			f.ForeignCPP.ResultPassing = "const-ref-copy"
			f.ForeignCPP.ResultLifetime = "until-copy"
		},
		"reference": func(f *Function) {
			f.ForeignCPP.ParameterPassing = []string{"const-ref", "value"}
			f.ForeignCPP.NoEscape = true
		},
		"bool":        func(f *Function) { f.Parameters[0].Type = TypeBool },
		"array value": func(f *Function) { f.Parameters[0].Type = ArrayType(2, TypeU8) },
		"string view": func(f *Function) {
			f.Parameters[0].Type = TypeString
			f.ForeignCPP.ParameterPassing = []string{"string-view", "value"}
			f.ForeignCPP.NoEscape = true
		},
		"nested buffer": func(f *Function) {
			f.Parameters[0].Type = ArrayType(2, ArrayType(2, TypeU8))
			f.ForeignCPP.ParameterPassing = []string{"const-buffer", "value"}
			f.ForeignCPP.NoEscape = true
		},
		"mode length":       func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"value"} },
		"throwing contract": func(f *Function) { f.ForeignCPP.NoThrow = false },
		"header conflict":   func(f *Function) { f.ForeignCPP.Header = "foreign_cpp.hpp" },
	} {
		t.Run(name, func(t *testing.T) {
			m := cLinkageModule()
			edit(&m.Functions[1])
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("invalid C contract accepted")
			}
		})
	}
	// Explicit cpp and the omitted default may share the same header.
	m := foreignModule()
	m.Functions[0].ForeignCPP.LanguageLinkage = "cpp"
	cpp, err := EmitCPP(m)
	if err != nil || strings.Count(string(cpp), "#include \"foreign_cpp.hpp\"") != 1 {
		t.Fatal("default C++ header handling changed", err)
	}
}
