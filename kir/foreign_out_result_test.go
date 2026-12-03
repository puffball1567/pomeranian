package kir

import (
	"bytes"
	"strings"
	"testing"
)

func outResultModule(linkage, mode string, typ Type) Module {
	m := foreignModule()
	f := &m.Functions[1]
	f.Result = typ
	f.ForeignCPP.Header = "output.h"
	f.ForeignCPP.Symbol = "produce"
	f.ForeignCPP.LanguageLinkage = linkage
	f.ForeignCPP.ResultPassing = mode
	f.ForeignCPP.NoEscape = true
	return m
}

func TestForeignOutResultContract(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			for _, mode := range []string{"out-value", "out-buffer"} {
				result := typ
				if mode == "out-buffer" {
					result = ArrayType(3, typ)
				}
				m := outResultModule(linkage, mode, result)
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
					t.Fatal("output contract roundtrip changed")
				}
				cpp, err := EmitCPP(decoded)
				if err != nil {
					t.Fatal(err)
				}
				pointer := cppType(typ) + "*"
				call := "kir_target(p0, p1, &kir_output);"
				if mode == "out-buffer" {
					pointer += ", std::size_t"
					call = "kir_target(p0, p1, kir_output.data(), kir_output.size());"
				}
				exception := ""
				if linkage == "cpp" {
					exception = " noexcept"
				}
				for _, part := range []string{"using kir_target_type = void (*)(std::int8_t, std::int8_t, " + pointer + ")" + exception + ";", cppType(result) + " kir_output{};", call, "return kir_output;"} {
					if !strings.Contains(string(cpp), part) {
						t.Fatalf("missing output lowering: %s", part)
					}
				}
			}
		}
	}
	for _, size := range []uint64{0, 4096} {
		m := outResultModule("c", "out-buffer", ArrayType(size, TypeU8))
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if size == 0 && !strings.Contains(string(cpp), "kir_target(p0, p1, nullptr, kir_output.size());") {
			t.Fatal("empty output is not null/zero")
		}
	}
	m := outResultModule("cpp", "out-buffer", ArrayType(2, TypeU8))
	m.Functions[1].Parameters = nil
	if _, err := EmitCPP(m); err != nil {
		t.Fatal("output-only borrow rejected", err)
	}
}

func TestForeignOutResultRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for name, edit := range map[string]func(*Function){
			"escape":        func(f *Function) { f.ForeignCPP.NoEscape = false },
			"lifetime":      func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
			"void":          func(f *Function) { f.Result = TypeVoid },
			"scalar buffer": func(f *Function) { f.Result = TypeU8 },
			"bool buffer":   func(f *Function) { f.Result = ArrayType(2, TypeBool) },
			"string buffer": func(f *Function) { f.Result = ArrayType(2, TypeString) },
			"nested":        func(f *Function) { f.Result = ArrayType(2, ArrayType(2, TypeU8)) },
			"too large":     func(f *Function) { f.Result = ArrayType(4097, TypeU8) },
			"array value":   func(f *Function) { f.ForeignCPP.ResultPassing = "out-value" },
			"throw":         func(f *Function) { f.ForeignCPP.NoThrow = false },
			"fake verified": func(f *Function) { f.ForeignCPP.Safety = "verified" },
		} {
			if linkage == "cpp" && name == "bool buffer" {
				continue
			}
			t.Run(linkage+"/"+name, func(t *testing.T) {
				m := outResultModule(linkage, "out-buffer", ArrayType(2, TypeU8))
				edit(&m.Functions[1])
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("invalid output contract accepted")
				}
			})
		}
	}
}
