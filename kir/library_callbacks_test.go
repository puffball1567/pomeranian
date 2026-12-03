package kir

import (
	"strings"
	"testing"
)

func TestLibraryCallbackContract(t *testing.T) {
	callback := FunctionType([]Type{TypeI64}, TypeI64)
	for _, typ := range []Type{
		callback, FunctionType(nil, TypeVoid), ArrayType(2, callback),
		FunctionType([]Type{callback}, callback),
		FunctionType([]Type{ArrayType(2, TypeString)}, ArrayType(2, TypeString)),
		ArrayType(0, FunctionType(nil, TypeString)),
	} {
		m := scalarLibrary()
		if typeUsesStrings(typ) {
			m.Memory = MemoryHosted
		}
		m.Functions[0].Parameters = []Value{{Name: "input", Type: typ}}
		m.Functions[0].Result = typ
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "variable", Name: "input", Type: typ})}
		a, err := EmitLibrary(m, BackendCPP, "api")
		if err != nil {
			t.Fatal(err)
		}
		header := string(a.Header)
		if !strings.Contains(header, "#include <type_traits>") || !strings.Contains(header, "std::add_pointer_t<") || !strings.Contains(header, ") noexcept>") || strings.Contains(header, "kir_library_callable") {
			t.Fatalf("invalid callback header: %s", header)
		}
		if typeUsesStrings(typ) && !strings.Contains(header, "#include <string>") {
			t.Fatal("missing callback string declarations")
		}
		m.Functions[0].ExportC = true
		m.Functions[0].ExportSymbol = "answer"
		if Validate(m) == nil {
			t.Fatal("callback escaped into C ABI")
		}
	}
}

func TestLibraryCallbackPrivateTypes(t *testing.T) {
	record := RecordType([]RecordField{{Name: "x", Type: TypeI64}})
	for _, typ := range []Type{
		FunctionType([]Type{record}, TypeVoid), FunctionType(nil, record),
		FunctionType(nil, ArrayType(0, record)),
		ArrayType(0, FunctionType([]Type{FunctionType(nil, record)}, TypeVoid)),
	} {
		if libraryValue(typ) {
			t.Fatalf("private type escaped: %s", typ)
		}
	}
}
