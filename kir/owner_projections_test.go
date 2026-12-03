package kir

import (
	"bytes"
	"testing"
)

func projectedField(base Expression, name string, typ Type) Expression {
	return Expression{Op: "record-field", Type: typ, Name: name, Arguments: []Expression{base}}
}

func TestOwnerProjectionsTransport(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		owner := OwnedScalarType(element)
		typ := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}})
		value := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			value.Value = "true"
		}
		ctor := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag"}, Arguments: []Expression{{Op: "owned-new", Type: owner, Arguments: []Expression{value}}, {Op: "constant", Type: TypeI64, Value: "2"}}}
		r, s := ownedVar("r", typ), ownedVar("s", typ)
		read := Function{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "p", Type: owner}}, Result: element, Body: []Statement{ownedReturn(Expression{Op: "owned-read", Type: element, Arguments: []Expression{ownedVar("p", owner)}})}}
		fresh := Function{Name: "Fresh", Symbol: "fresh", Result: typ, Body: []Statement{ownedReturn(ctor)}}
		for _, base := range []Expression{r, ctor, ownedCall("fresh", typ), selectValue(effectBool(false), r, s)} {
			field := projectedField(base, "owner", owner)
			result := selectValue(effectBool(true), ownedCall("read", element, field), Expression{Op: "owned-read", Type: element, Arguments: []Expression{field}})
			m := Module{Version: Version, Name: "owner_projection", Memory: MemoryHosted, Entry: "entry", Functions: []Function{read, fresh, {Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedDeclare("r", ctor), ownedDeclare("s", ctor), ownedReturn(result)}}}}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, base.Op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable owner projection transport", err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(element, base.Op, err)
			}
		}
	}
}

func TestOwnerProjectionsBorrowAndMove(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	typ := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}})
	r, s := ownedVar("r", typ), ownedVar("s", typ)
	for _, selected := range []bool{false, true} {
		base := r
		if selected {
			base = selectValue(effectBool(true), r, s)
		}
		field := projectedField(base, "owner", owner)
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			functions := map[string]Function{"read": {Symbol: "read", Result: TypeI64, Parameters: []Value{{Name: "p", Type: owner, Ownership: mode}}}}
			e := selectValue(effectBool(true), ownedCall("read", TypeI64, field), Expression{Op: "constant", Type: TypeI64, Value: "0"})
			flow := ownershipFlow{types: map[string]Type{"r": typ, "s": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{"r": true}, references: map[string]referenceOrigins{}}
			err := validateOwnershipValue(e, &flow, functions)
			if (err != nil) != (!selected && mode != OwnershipBorrow) {
				t.Fatal("field borrow must distinguish a selected owner from a readonly binding", selected, mode, err)
			}
			if err == nil && (flow.moved["r"] != selected || flow.moved["s"] != selected) {
				t.Fatal("field observation lost whole-record transfer state", selected, flow.moved)
			}
		}
	}
	field := projectedField(r, "owner", owner)
	if ownerSelectionBranch(field) {
		t.Fatal("partial field became an independent selected owner")
	}
	for _, bad := range []Expression{
		{Op: "record-field", Type: owner, Name: "owner"},
		projectedField(r, "unknown", owner),
		projectedField(r, "tag", owner),
		projectedField(Expression{Op: "intrinsic", Type: typ, Intrinsic: CPPMoveIntrinsic}, "owner", owner),
	} {
		if ownerRecordProjection(bad) {
			t.Fatal("unproved projection admitted", bad)
		}
	}
}

func TestOwnerProjectionsMetadataAndInference(t *testing.T) {
	m := ownedRecordModule()
	typ := m.Functions[0].Parameters[0].Type
	r := ownedVar("r", typ)
	field := projectedField(r, "p", OwnedScalarType(TypeU32))
	metadata := projectedField(r, "n", TypeU32)
	result := selectValue(effectBool(true), ownedRead(field), metadata)
	m.Functions[0].Body = []Statement{ownedReturn(result)}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if InferOwnership(m).Functions[0].Parameters[0].Ownership != OwnershipBorrow {
		t.Fatal("read-only field access consumed its record")
	}
	if !conditionalBoxArgument(metadata) || !cppValueSequenceArgument(metadata) || !cppValueSequenceArgument(ownedRead(field)) {
		t.Fatal("copyable field result lost checked staging")
	}
	clone := Function{Name: "Clone", Symbol: "clone", Parameters: []Value{{Name: "p", Type: field.Type}}, Result: field.Type, Body: []Statement{ownedReturn(ownedNew(ownedRead(ownedVar("p", field.Type))))}}
	m.Functions = append(m.Functions, clone)
	if !ownerSelectionBranch(ownedCall("clone", field.Type, field)) {
		t.Fatal("fresh factory could not borrow a field")
	}
	m.Functions[0].Body = []Statement{ownedReturn(ownedRead(selectValue(effectBool(true), ownedCall("clone", field.Type, field), ownedCall("clone", field.Type, field))))}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
}
