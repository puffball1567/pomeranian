package kir

import (
	"bytes"
	"strings"
	"testing"
)

func ownedArrayModule() Module {
	box := OwnedScalarType(TypeI64)
	array := DynamicArrayType(box)
	value := Expression{Op: "owned-new", Type: box, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "7"}}}
	p := ownedVar("p", box)
	xs := ownedVar("xs", array)
	literal := Expression{Op: "dynamic-new", Type: array, Arguments: []Expression{p}}
	appended := Expression{Op: "dynamic-append", Type: array, Arguments: []Expression{xs, p}}
	index := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	read := Expression{Op: "dynamic-box-read", Type: dynamicArrayResult(TypeI64), Arguments: []Expression{xs, index}}
	change := Expression{Op: "dynamic-box-write", Type: TypeBool, Arguments: []Expression{xs, index, {Op: "constant", Type: TypeI64, Value: "9"}}}
	field := Expression{Op: "record-field", Type: TypeI64, Name: "value", Arguments: []Expression{read}}
	items := ownedVar("items", array)
	entryRead := field
	entryRead.Arguments = append([]Expression(nil), field.Arguments...)
	entryRead.Arguments[0].Arguments = append([]Expression(nil), read.Arguments...)
	entryRead.Arguments[0].Arguments[0] = items
	return Module{Version: Version, Name: "ownarrays", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Make", Symbol: "make_array", Parameters: []Value{{Name: "p", Type: box}}, Result: array, Body: []Statement{ownedReturn(literal)}},
		{Name: "Add", Symbol: "add", Parameters: []Value{{Name: "xs", Type: array}, {Name: "p", Type: box}}, Result: array, Body: []Statement{ownedReturn(appended)}},
		{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "xs", Type: array}}, Result: TypeI64, Body: []Statement{ownedReturn(field)}},
		{Name: "Change", Symbol: "change", Parameters: []Value{{Name: "xs", Type: array}}, Result: TypeBool, Body: []Statement{ownedReturn(change)}},
		{Name: "Forward", Symbol: "forward", Parameters: []Value{{Name: "xs", Type: array}}, Result: array, Body: []Statement{ownedReturn(xs)}},
		{Name: "result", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{ownedDeclare("p", value), ownedDeclare("items", ownedCall("make_array", array, p)), ownedReturn(entryRead)}},
	}}
}
func TestOwnedArrayContracts(t *testing.T) {
	m := ownedArrayModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("owned array transport changed", err)
	}
	inferred := InferOwnership(m)
	for _, f := range inferred.Functions {
		for _, p := range f.Parameters {
			want := OwnershipConsume
			if f.Name == "Read" {
				want = OwnershipBorrow
			}
			if f.Name == "Change" {
				want = OwnershipBorrowMut
			}
			if p.Ownership != want {
				t.Fatal(f.Name, p.Name, p.Ownership, want)
			}
		}
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(decoded, "sample"); err == nil {
		t.Fatal("owned arrays escaped C++ target policy")
	}
	for _, bad := range []Type{DynamicArrayType(ArrayType(1, OwnedScalarType(TypeI64))), DynamicArrayType(DynamicArrayType(OwnedScalarType(TypeI64))), ArrayType(1, DynamicArrayType(OwnedScalarType(TypeI64)))} {
		if validFunctionType(bad, nil) {
			t.Fatal("unmodeled nested owner storage accepted", bad)
		}
	}
}
func TestOwnedArrayFlowRejections(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*Module)
	}{
		{"used after insertion", func(m *Module) {
			m.Functions[5].Body = append(m.Functions[5].Body[:2], ownedReturn(Expression{Op: "owned-read", Type: TypeI64, Arguments: []Expression{ownedVar("p", OwnedScalarType(TypeI64))}}))
		}},
		{"same box twice", func(m *Module) { e := m.Functions[0].Body[0].Value; e.Arguments = append(e.Arguments, e.Arguments[0]) }},
		{"readonly borrow mutation", func(m *Module) { m.Functions[3].Parameters[0].Ownership = OwnershipBorrow }},
		{"copy mode owner parameter", func(m *Module) { m.Functions[4].Parameters[0].Ownership = OwnershipValue }},
		{"unused owner variable discard", func(m *Module) {
			m.Functions[5].Body = append(m.Functions[5].Body[:2], ownedDiscard(ownedVar("items", m.Functions[4].Result)), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"}))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := ownedArrayModule()
			test.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("unsafe ownership flow accepted")
			}
			if out, err := EmitCPP(m); err == nil || len(out) != 0 {
				t.Fatal("ownership rejection bypassed")
			}
		})
	}
	// Reading a payload cannot expose a Box handle or borrow into vector storage.
	m := ownedArrayModule()
	m.Functions[2].Body[0].Value.Arguments[0].Type = dynamicArrayResult(OwnedScalarType(TypeI64))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "payload") {
		t.Fatal("array read exported owner storage", err)
	}
}

func TestOwnedArrayLoopBackedge(t *testing.T) {
	m := ownedArrayModule()
	array := m.Functions[4].Result
	addition := Expression{Op: "dynamic-append", Type: array, Arguments: []Expression{ownedVar("items", array), {Op: "owned-new", Type: OwnedScalarType(TypeI64), Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "3"}}}}}
	flag := Expression{Op: "constant", Type: TypeBool, Value: "false"}
	update := Statement{Op: "assign", Type: array, Name: "items", Value: &addition}
	loop := Statement{Op: "while", Condition: &flag, Body: []Statement{update}}
	f := &m.Functions[5]
	f.Body = append(f.Body[:2], loop, f.Body[2])
	if err := Validate(m); err != nil {
		t.Fatal("restored array backedge rejected", err)
	}
	f.Body[2].Body = []Statement{ownedDiscard(addition)}
	if err := Validate(m); err == nil {
		t.Fatal("unrestored outer array transfer crossed a backedge")
	}
}
