package kir

import (
	"bytes"
	"strings"
	"testing"
)

func stringOutputModule(status Type) Module {
	value := RecordType([]RecordField{{"text", TypeString}, {"copy", TypeString}, {"ready", TypeBool}, {"written", TypeU32}, {"flags", ArrayType(3, TypeBool)}})
	mode, result := "out-fields", value
	if status != TypeVoid {
		mode, result = "out-fields-status", statusRecord(status, value)
	}
	m := outResultModule("cpp", mode, result)
	m.Functions[1].ForeignCPP.OutputFields = []string{"text", "copy", "written", "ready", "flags"}
	m.Functions[1].ForeignCPP.OutputPassing = []string{"reference", "reference", "pointer", "reference", "buffer"}
	return m
}

func TestForeignOutputStrings(t *testing.T) {
	for _, status := range []Type{TypeVoid, TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		m := stringOutputModule(status)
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
			t.Fatal("owning string output roundtrip", err)
		}
		cpp, err := EmitCPP(d)
		if err != nil || !strings.Contains(string(cpp), "std::string&, std::string&, std::uint32_t*, bool&, bool*, std::size_t") {
			t.Fatal("owning string output native signature", err)
		}
		m.Functions[1].ForeignCPP.LanguageLinkage = "c"
		if Validate(m) == nil {
			t.Fatal("C owning output accepted")
		}
	}
}

func TestForeignOutputStringsRejections(t *testing.T) {
	for name, edit := range map[string]func(*Function){
		"implicit pointer": func(f *Function) { f.ForeignCPP.OutputPassing = nil },
		"string pointer":   func(f *Function) { f.ForeignCPP.OutputPassing[0] = "pointer" },
		"string buffer":    func(f *Function) { f.ForeignCPP.OutputPassing[0] = "buffer" },
		"array reference":  func(f *Function) { f.ForeignCPP.OutputPassing[4] = "reference" },
		"escaping":         func(f *Function) { f.ForeignCPP.NoEscape = false },
		"throwing":         func(f *Function) { f.ForeignCPP.NoThrow = false },
		"borrowed result":  func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
		"string status":    func(f *Function) { value, _, _ := foreignOutTypes(*f); f.Result = statusRecord(TypeString, value) },
		"shape budget": func(f *Function) {
			f.Result = statusRecord(TypeBool, RecordType([]RecordField{{"text", TypeString}, {"copy", TypeString}, {"ready", TypeBool}, {"written", TypeU32}, {"flags", ArrayType(4092, TypeBool)}}))
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := stringOutputModule(TypeBool)
			edit(&m.Functions[1])
			if Validate(m) == nil {
				t.Fatal("invalid owning string output accepted")
			}
		})
	}
	// String storage consumes one shape unit, not a fabricated byte capacity.
	m := stringOutputModule(TypeBool)
	m.Functions[1].Result = statusRecord(TypeBool, RecordType([]RecordField{{"text", TypeString}, {"copy", TypeString}, {"ready", TypeBool}, {"written", TypeU32}, {"flags", ArrayType(4091, TypeBool)}}))
	if Validate(m) != nil {
		t.Fatal("valid mixed shape boundary rejected")
	}
}
