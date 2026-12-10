package kir

import (
	"strings"
	"testing"
)

func TestKoichiroBoxMemLowersOnlyMarkedInitializers(t *testing.T) {
	box := func(name, value string, marked bool) Statement {
		statement := ownedDeclare(name, ownedNew(Expression{Op: "constant", Type: TypeI64, Value: value}))
		statement.KoichiroMem = marked
		return statement
	}
	owner := OwnedScalarType(TypeI64)
	module := Module{Version: Version, Name: "box_mem", Entry: "entry", Memory: MemoryHosted, Functions: []Function{{
		Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
		Body: []Statement{box("marked", "42", true), box("plain", "0", false),
			ownedReturn(ownedRead(ownedVar("marked", owner)))},
	}}}
	code, err := EmitExecutable(module, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !module.NeedsSourceKoichiro() || !strings.Contains(string(code), "// @mem kir_box_allocation { free: delete, owner: kir_box_allocated_payload }") ||
		!strings.Contains(string(code), "::kir_checked_box_allocate(42") ||
		strings.Contains(string(code), "::kir_checked_box_allocate(0") {
		t.Fatalf("lost or misapplied the allocation obligation:\n%s", code)
	}
	module.Functions[0].Body[0].KoichiroCopy = true
	if err := Validate(module); err == nil {
		t.Fatal("accepted incompatible allocation annotations")
	}
}
