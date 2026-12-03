package kir

import (
	"bytes"
	"strings"
	"testing"
)

func orderedOwnerModule(array bool) Module {
	m := noConsumeModule()
	typ := m.Functions[0].Parameters[0].Type
	r := ownedVar("r", typ)
	field := Expression{Op: "record-field", Name: "p", Type: OwnedScalarType(TypeU32), Arguments: []Expression{r}}
	m.Functions = append(m.Functions, Function{Name: "Before", Symbol: "before", Parameters: []Value{{Name: "r", Type: typ, NoConsume: true}, {Name: "n", Type: TypeU32}}, Result: TypeU32, Body: []Statement{
		ownedDeclare("old", ownedRead(field)), ownedDiscard(ownedWrite(field, ownedVar("n", TypeU32))), ownedReturn(ownedVar("old", TypeU32)),
	}})
	a := ownedCall("before", TypeU32, r, effectConstant(42))
	b := ownedCall("before", TypeU32, r, effectConstant(0))
	if array {
		values := Expression{Op: "array-new", Type: ArrayType(2, TypeU32), Arguments: []Expression{a, b}}
		index := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("values", values.Type), effectConstant(1)}}
		m.Functions[2].Body = append(m.Functions[2].Body[:1], ownedDeclare("values", values), ownedReturn(index))
	} else {
		m.Functions[2].Body[1] = ownedReturn(effectBinary("+", TypeU32, a, b))
	}
	return m
}

func TestOrderedOwnerValuesTransport(t *testing.T) {
	for _, array := range []bool{false, true} {
		m := orderedOwnerModule(array)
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
			t.Fatal("ordered values transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		if !array && !strings.Contains(string(cpp), "auto kir_ordered0 = before(") {
			t.Fatal("missing ordered full-expression snapshots")
		}
	}
}

func TestOrderedOwnerValuesRejectCapabilities(t *testing.T) {
	for _, typ := range []Type{OwnedScalarType(TypeU32), ScalarRefType(TypeU32), RecordType([]RecordField{{"ref", ScalarRefType(TypeU32)}})} {
		if orderedOwnerCopyType(typ) {
			t.Fatal("capability became independent snapshot", typ)
		}
	}
	fs := functionMap(InferOwnership(orderedOwnerModule(false)))
	e := effectBinary("&&", TypeBool, ownedCall("before", TypeBool), ownedCall("before", TypeBool))
	if orderedOwnerValue(e, fs) {
		t.Fatal("lazy operands cannot be eagerly staged")
	}
}
