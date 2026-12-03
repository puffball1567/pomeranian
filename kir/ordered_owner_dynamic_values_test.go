package kir

import "testing"

func TestOrderedOwnerDynamicValues(t *testing.T) {
	m := orderedOwnerModule(true)
	declaration := &m.Functions[2].Body[1]
	declaration.Type = DynamicArrayType(TypeU32)
	declaration.Value.Type = declaration.Type
	declaration.Value.Op = "dynamic-new"
	r := m.Functions[0].Parameters[0].Type
	m.Functions[2].Body[2] = ownedReturn(ownedCall("read", TypeU32, ownedVar("r", r)))
	if _, _, err := Encode(m); err != nil {
		t.Fatal("ordered rest-pack values rejected", err)
	}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
}
