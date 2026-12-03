package kir

import (
	"strings"
	"testing"
)

func TestLibraryStringContract(t *testing.T) {
	for _, typ := range []Type{TypeString, ArrayType(0, TypeString), ArrayType(3, TypeString), ArrayType(2, ArrayType(2, TypeString))} {
		m := scalarLibrary()
		m.Memory = MemoryHosted
		m.Functions[0].Parameters = []Value{{Name: "input", Type: typ}}
		m.Functions[0].Result = typ
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "variable", Name: "input", Type: typ})}
		a, err := EmitLibrary(m, BackendCPP, "api")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(a.Header), "#include <string>") || !strings.Contains(string(a.Source), "std::move(p0)") {
			t.Fatal("string API must declare standard strings and transfer wrapper-owned arguments")
		}
		if _, err := EmitLibrary(m, BackendGo, "api"); err == nil {
			t.Fatal("retained Go target accepted hosted string operations")
		}
		m.Memory = ""
		if Validate(m) == nil {
			t.Fatal("public string accepted without hosted memory")
		}
		m.Memory = MemoryHosted
		m.Functions[0].ExportC = true
		m.Functions[0].ExportSymbol = "answer"
		if Validate(m) == nil {
			t.Fatal("C ABI string accepted")
		}
		m.Functions[0].ExportC = false
		m.Functions[0].ExportSymbol = ""
		m.Functions[0].Result = TypeVoid
		m.Functions[0].Body = nil
		if _, err := EmitLibrary(m, BackendCPP, "api"); err != nil {
			t.Fatal(err)
		}
		m.Functions[0].ExportC = true
		m.Functions[0].ExportSymbol = "answer"
		if Validate(m) == nil {
			t.Fatal("C ABI string parameter accepted")
		}
	}
}
