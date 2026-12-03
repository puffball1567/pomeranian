package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestLibraryRecordContract(t *testing.T) {
	leaf := RecordType([]RecordField{{Name: "value", Type: TypeI64}, {Name: "text", Type: TypeString}})
	callback := FunctionType([]Type{TypeI64}, TypeI64)
	for _, typ := range []Type{
		leaf, ArrayType(2, leaf), ArrayType(0, leaf), ArrayType(2, ArrayType(2, leaf)),
		RecordType(nil), RecordType([]RecordField{{Name: "data", Type: ArrayType(2, leaf)}, {Name: "callback", Type: callback}}),
	} {
		m := scalarLibrary()
		m.Memory = MemoryHosted
		m.Functions[0].Parameters = []Value{{Name: "input", Type: typ}}
		m.Functions[0].Result = typ
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "variable", Name: "input", Type: typ})}
		before, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		a, err := EmitLibrary(m, BackendCPP, "sample")
		if err != nil {
			t.Fatal(err)
		}
		after, _, err := Encode(m)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("library emitter mutated record module")
		}
		if strings.Contains(string(a.Header), "kir_records") || strings.Contains(string(a.Header), " F0") || !strings.Contains(string(a.Header), "using Parameter0 = ") || !strings.Contains(string(a.Header), "using Result = ") {
			t.Fatalf("invalid public record header: %s", a.Header)
		}
		if !strings.Contains(string(a.Source), "::kir_library_to_private(::std::move(p0))") || !strings.Contains(string(a.Source), "::kir_library_to_public(::kir_library_callable_0(") {
			t.Fatal("missing record value adapters")
		}
		if _, err := EmitLibrary(m, BackendGo, "sample"); err == nil {
			t.Fatal("public records accepted by retained Go output")
		}
		m.Exports[0].Name = "types"
		if Validate(m) == nil {
			t.Fatal("record namespace collision accepted")
		}
		m.Exports[0].Name = "answer"
		m.Functions[0].ExportC = true
		m.Functions[0].ExportSymbol = "answer"
		if Validate(m) == nil {
			t.Fatal("public records accepted by C ABI")
		}
	}
}

func TestLibraryRecordFieldContract(t *testing.T) {
	for _, name := range []string{"class", "_hidden", "a__b", "operator", "alignas"} {
		typ := RecordType([]RecordField{{Name: name, Type: TypeI64}})
		if libraryValue(typ) {
			t.Fatalf("nonportable public field accepted: %s", name)
		}
	}
	typ := RecordType([]RecordField{{Name: "callback", Type: FunctionType(nil, RecordType([]RecordField{{Name: "x", Type: TypeI64}}))}})
	if libraryValue(typ) {
		t.Fatal("record callback requires an unsupported ABI adapter")
	}
}
