package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeStringResultContracts(t *testing.T) {
	for _, mode := range []string{"string-value", "string-view-copy", "const-ref-copy", "ref-copy", "const-rvalue-ref-copy", "rvalue-ref-copy"} {
		for _, free := range []bool{false, true} {
			m := nativeObjectModule()
			if free {
				m = nativeFreeOperatorModule("native_fixture::text", "const-ref", false)
			}
			f := &m.Functions[1]
			f.Result = TypeString
			f.ForeignCPP.ResultPassing = mode
			if mode != "string-value" {
				f.ForeignCPP.ResultLifetime = "until-copy"
			}
			m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
			b, _, err := Encode(m)
			if err != nil {
				t.Fatal(mode, free, err)
			}
			round, err := Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(round)
			if err != nil || !bytes.Equal(b, again) {
				t.Fatal("native string transport", err)
			}
			cpp, err := EmitCPP(round)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "string-view-copy" && !strings.Contains(string(cpp), "if (kir_view.empty()) return std::string{};") {
				t.Fatal("empty view guard missing")
			}
			if _, ref := NativeReferenceResultProjection(mode); ref && !strings.Contains(string(cpp), "return std::string(native_string);") {
				t.Fatal("string reference could move instead of copying")
			}
		}
	}
}

func TestNativeStringArgumentContracts(t *testing.T) {
	for _, mode := range []string{"string-value", "string-const-ref", "string-view", "string-rvalue-ref", "string-const-rvalue-ref", "string-view-const-ref"} {
		m := nativeObjectModule()
		f := &m.Functions[2]
		f.Parameters[1].Type = TypeString
		f.ForeignCPP.ParameterPassing = []string{"receiver", mode}
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(mode, err)
		}
		for _, want := range map[string][]string{"string-value": {"std::string)", "std::move(p1)"}, "string-const-ref": {"const std::string&)", "static_cast<const std::string&>(p1)"}, "string-view": {"std::string_view)", "std::string_view(p1.data(), p1.size())"}, "string-rvalue-ref": {"std::string&&)", "std::move(p1)"}, "string-const-rvalue-ref": {"const std::string&&)", "static_cast<const std::string&&>(std::move(p1))"}, "string-view-const-ref": {"const std::string_view&)", "std::string_view(p1.data(), p1.size())"}}[mode] {
			if !bytes.Contains(cpp, []byte(want)) {
				t.Fatal("native string argument lost", want)
			}
		}
	}
}

func TestNativeStringGuards(t *testing.T) {
	for _, change := range []func(*Function){
		func(f *Function) { f.ForeignCPP.ResultPassing = "" },
		func(f *Function) { f.ForeignCPP.ResultLifetime = "receiver" },
		func(f *Function) { f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.ForeignCPP.NoThrow = false },
		func(f *Function) { f.Result = ArrayType(2, TypeString) },
		func(f *Function) { f.Result = TypeI64 },
	} {
		m := nativeObjectModule()
		f := &m.Functions[1]
		f.Result = TypeString
		f.ForeignCPP.ResultPassing = "string-view-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
		change(f)
		if Validate(m) == nil {
			t.Fatal("invalid string result contract accepted")
		}
	}
	for _, mode := range []string{"value", "const-ref", "c-string", "ref", "rvalue-ref", "const-rvalue-ref", "string-ref", "string-view-ref"} {
		m := nativeObjectModule()
		f := &m.Functions[2]
		f.Parameters[1].Type = TypeString
		f.ForeignCPP.ParameterPassing = []string{"receiver", mode}
		if Validate(m) == nil {
			t.Fatal("invalid native string input mode accepted", mode)
		}
	}
}
