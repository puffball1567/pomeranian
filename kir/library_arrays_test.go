package kir

import (
	"strings"
	"testing"
)

func TestLibraryArrayContract(t *testing.T) {
	for _, typ := range []Type{ArrayType(0, TypeBool), ArrayType(3, TypeI64), ArrayType(2, ArrayType(2, TypeU8))} {
		m := scalarLibrary()
		m.Functions[0].Parameters = []Value{{Name: "input", Type: typ}}
		m.Functions[0].Result = typ
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "variable", Name: "input", Type: typ})}
		for _, backend := range []Backend{BackendCPP, BackendGo} {
			a, err := EmitLibrary(m, backend, "api")
			if err != nil {
				t.Fatal(err)
			}
			if backend == BackendCPP && (!strings.Contains(string(a.Header), "#include <array>") || !strings.Contains(string(a.Header), "std::array<")) {
				t.Fatal("header not self-contained")
			}
		}
		m.Functions[0].ExportC = true
		m.Functions[0].ExportSymbol = "answer"
		if Validate(m) == nil {
			t.Fatal("C ABI array accepted")
		}
	}
	if libraryValue(ArrayType(2, FunctionType(nil, RecordType([]RecordField{{Name: "x", Type: TypeI64}})))) {
		t.Fatal("public callback array with private record signature")
	}
}
