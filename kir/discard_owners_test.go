package kir

import (
	"bytes"
	"strings"
	"testing"
)

func discardedBoxModule() Module {
	typ := OwnedScalarType(TypeU32)
	one := effectConstant(1)
	return Module{Version: Version, Name: "discarded_box", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Create", Symbol: "create", Parameters: []Value{{Name: "n", Type: TypeU32}}, Result: typ, Body: []Statement{ownedReturn(ownedNew(ownedVar("n", TypeU32)))}},
		{Name: "Pass", Symbol: "pass", Parameters: []Value{{Name: "v", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("v", typ))}},
		{Name: "Result", Symbol: "entry", Result: TypeU32, ExportC: true, Body: []Statement{ownedDeclare("x", ownedNew(one)), ownedDiscard(ownedCall("create", typ, one)), ownedDiscard(ownedNew(one)), ownedReturn(one)}},
	}}
}
func TestDiscardScalarOwnerResults(t *testing.T) {
	m := discardedBoxModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("discarded owner transport", err)
	}
	cpp, err := EmitCPP(n)
	if err != nil || !strings.Contains(string(cpp), "(void)(create(") {
		t.Fatal("discard must retain the independent call result", err)
	}
}
func TestDiscardScalarOwnerRequiresTemporary(t *testing.T) {
	box := OwnedScalarType(TypeU32)
	for _, e := range []Expression{ownedVar("x", box), {Op: "intrinsic", Intrinsic: CPPMoveIntrinsic, Type: box, Arguments: []Expression{ownedVar("x", box)}}, {Op: "record-field", Type: box, Name: "owner", Arguments: []Expression{ownedVar("r", RecordType([]RecordField{{"owner", box}}))}}} {
		m := discardedBoxModule()
		m.Functions[2].Body[1] = ownedDiscard(e)
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "fresh constructor or call result") {
			t.Fatal("an lvalue cast must not count as destruction", e.Op, err)
		}
	}
}
func TestDiscardScalarOwnerRetainsTransfers(t *testing.T) {
	m := discardedBoxModule()
	typ := OwnedScalarType(TypeU32)
	m.Functions[2].Body[1] = ownedDiscard(ownedCall("pass", typ, ownedVar("x", typ)))
	m.Functions[2].Body[3] = ownedReturn(ownedRead(ownedVar("x", typ)))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("discarded returned owner lost its input transfer", err)
	}
}
