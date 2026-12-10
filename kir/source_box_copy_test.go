package kir

import (
	"strings"
	"testing"
)

func TestKoichiroBoxCopyUsesReadBorrow(t *testing.T) {
	typ := OwnedScalarType(TypeI64)
	source := ownedVar("original", typ)
	clone := ownedDeclare("copy", ownedNew(ownedRead(source)))
	clone.KoichiroCopy = true
	m := Module{Version: Version, Name: "box_copy", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Duplicate", Symbol: "duplicate", Result: typ, Parameters: []Value{{Name: "original", Type: typ}},
			Body: []Statement{clone, ownedReturn(ownedVar("copy", typ))}},
		{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}},
	}}
	if !m.NeedsSourceKoichiro() || InferOwnership(m).Functions[0].Parameters[0].Ownership != OwnershipBorrow {
		t.Fatal("the copy consumed its input or lost its verification obligation")
	}
	code, err := EmitExecutable(m, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(code), "// @copy kir_box_copy") != 1 ||
		!strings.Contains(string(code), "(p0).kir_checked_box_copy()") {
		t.Fatal("the checked copy did not reach the concrete C++ borrow")
	}
	m.Functions[0].Body[0].Value = &source
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "@copy requires a Box declaration") {
		t.Fatalf("accepted a forged formation of the copy: %v", err)
	}
}
