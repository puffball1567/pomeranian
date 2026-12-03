package kir

import (
	"bytes"
	"testing"
)

var stringViewReferenceModes = []string{"string-view-ref-copy", "string-view-const-ref-copy", "string-view-rvalue-ref-copy", "string-view-const-rvalue-ref-copy"}

func TestNativeStringViewReferences(t *testing.T) {
	for _, mode := range stringViewReferenceModes {
		life, ok := NativeReferenceResultLifetime(mode)
		if !ok || life != "until-copy" {
			t.Fatal("view reference lifetime lookup", mode)
		}
		for _, native := range []bool{false, true} {
			m := foreignModule()
			f := &m.Functions[1]
			if native {
				m = nativeObjectModule()
				f = &m.Functions[1]
				m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
			}
			f.Result = TypeString
			f.ForeignCPP.ResultPassing = mode
			f.ForeignCPP.ResultLifetime = "until-copy"
			b, _, err := Encode(m)
			if err != nil {
				t.Fatal(mode, native, err)
			}
			n, err := Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(n)
			if err != nil || !bytes.Equal(b, again) {
				t.Fatal("view reference transport", err)
			}
			cpp, err := EmitCPP(n)
			if err != nil {
				t.Fatal(err)
			}
			p, _ := NativeStringViewResultProjection(mode)
			typ := "std::string_view"
			if p.Const {
				typ = "const " + typ
			}
			if p.Rvalue {
				typ += "&&"
			} else {
				typ += "&"
			}
			for _, want := range []string{typ + " (", "const auto kir_view = ", "if (kir_view.empty()) return std::string{};", "return std::string(kir_view.data(), kir_view.size());", "#include <string_view>"} {
				if !bytes.Contains(cpp, []byte(want)) {
					t.Fatal("view result emission", mode, want)
				}
			}
			f.ForeignCPP.ResultLifetime = ""
			if Validate(m) == nil {
				t.Fatal("view result without lifetime accepted")
			}
		}
	}
}
func TestNativeStringViewRvalueArguments(t *testing.T) {
	for _, mode := range []string{"string-view-const-ref", "string-view-rvalue-ref", "string-view-const-rvalue-ref"} {
		m := nativeObjectModule()
		f := &m.Functions[0]
		f.Parameters = []Value{{Name: "input", Type: TypeString}}
		f.ForeignCPP.ParameterPassing = []string{mode}
		m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		typ := "std::string_view&&"
		if mode == "string-view-const-ref" {
			typ = "const std::string_view&"
		}
		if mode == "string-view-const-rvalue-ref" {
			typ = "const std::string_view&&"
		}
		if !bytes.Contains(cpp, []byte("is_nothrow_constructible_v<"+cppNativeObjectName(f.Result)+", "+typ+">")) {
			t.Fatal("view constructor lost actual category", mode)
		}
		if mode != "string-view-rvalue-ref" && !bytes.Contains(cpp, []byte("static_cast<"+typ+">(std::string_view(p0.data(), p0.size()))")) {
			t.Fatal("view constructor could select the wrong overload", mode)
		}
	}
	for _, mode := range stringViewReferenceModes {
		m := foreignModule()
		f := &m.Functions[1]
		f.Result = TypeU64
		f.ForeignCPP.ResultPassing = mode
		f.ForeignCPP.ResultLifetime = "until-copy"
		if Validate(m) == nil {
			t.Fatal("view copy into scalar accepted")
		}
	}
}
