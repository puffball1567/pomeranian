package kir

import (
	"strings"
	"testing"
)

func TestKoichiroBoxAllocatorMarksOnlySelectedInitializers(t *testing.T) {
	box := func(name, value string) Statement {
		return ownedDeclare(name, ownedNew(Expression{Op: "constant", Type: TypeI64, Value: value}))
	}
	marked, mem, plain := box("marked", "41"), box("mem", "1"), box("plain", "0")
	marked.KoichiroAllocator, mem.KoichiroMem = true, true
	owner := OwnedScalarType(TypeI64)
	f := Function{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{
		marked, mem, plain, ownedReturn(ownedRead(ownedVar("marked", owner))),
	}}
	m := Module{Version: Version, Name: "box_allocator", Entry: "entry", Memory: MemoryHosted, Functions: []Function{f}}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !m.NeedsSourceKoichiro() || strings.Count(string(code), "// @allocator kir_box_family {") != 1 ||
		!strings.Contains(string(code), "::kir_checked_box_family(41") ||
		!strings.Contains(string(code), "::kir_checked_box_allocate(1") ||
		strings.Contains(string(code), "::kir_checked_box_family(0") {
		t.Fatal("the allocator family did not follow the marked initializer")
	}
	m.Functions[0].Body[0].KoichiroMem = true
	if err := Validate(m); err == nil {
		t.Fatal("accepted two allocation annotations on the same declaration")
	}
}
