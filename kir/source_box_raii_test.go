package kir

import (
	"strings"
	"testing"
)

func TestKoichiroBoxRAIIRequiresTheGeneratedOwnerType(t *testing.T) {
	value := Expression{Op: "constant", Type: TypeI64, Value: "42"}
	f := Function{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
		KoichiroBoxRAII: true, Body: []Statement{ownedReturn(value)}}
	m := Module{Version: Version, Name: "raii_box", Entry: "entry", Memory: MemoryHosted, Functions: []Function{f}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@raii requires Box use") {
		t.Fatalf("accepted a RAII request without its owner type: %v", err)
	}
	m.Functions[0].Body = []Statement{
		ownedDeclare("owner", ownedNew(value)),
		ownedReturn(ownedRead(ownedVar("owner", OwnedScalarType(TypeI64)))),
	}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !m.NeedsSourceKoichiro() || strings.Count(string(code), "// @raii(kir_owned_scalar)\n") != 1 {
		t.Fatal("lost ownership verification or the C++ Box type marker")
	}
}
