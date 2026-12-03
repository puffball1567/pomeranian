package kir

import (
	"bytes"
	"strings"
	"testing"
)

func mutableProjectionModule(element Type, kind string) Module {
	owner := OwnedScalarType(element)
	typ := RecordType([]RecordField{{"owner", owner}, {"other", owner}, {"tag", TypeI64}})
	value := Expression{Op: "constant", Type: element, Value: "1"}
	next := value
	next.Value = "2"
	if element == TypeBool {
		value.Value = "true"
		next.Value = "false"
	}
	ctor := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "other", "tag"}, Arguments: []Expression{ownedNew(value), ownedNew(value), {Op: "constant", Type: TypeI64, Value: "7"}}}
	r := ownedVar("r", typ)
	field := projectedField(r, "owner", owner)
	bump := Function{Name: "Bump", Symbol: "bump", Parameters: []Value{{Name: "p", Type: owner}, {Name: "value", Type: element}}, Result: TypeVoid, Body: []Statement{ownedDiscard(ownedWrite(ownedVar("p", owner), ownedVar("value", element)))}}
	update := ownedCall("bump", TypeVoid, field, ownedVar("value", element))
	forward := Function{Name: "Forward", Symbol: "forward", Parameters: []Value{{Name: "r", Type: typ}, {Name: "value", Type: element}}, Result: element, Body: []Statement{ownedDiscard(update), ownedReturn(ownedRead(field))}}
	invoke := ownedWrite(field, next)
	if kind == "field call" {
		invoke = ownedCall("bump", TypeVoid, field, next)
	}
	if kind == "record call" {
		invoke = ownedCall("forward", element, r, next)
	}
	entry := Function{Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedDeclare("r", ctor), ownedDiscard(invoke), ownedReturn(ownedRead(field))}}
	return Module{Version: Version, Name: "mutable_fields", Memory: MemoryHosted, Entry: "entry", Functions: []Function{forward, bump, entry}}
}

func TestOwnerMutableProjectionsTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, kind := range []string{"direct", "field call", "record call"} {
			m := mutableProjectionModule(element, kind)
			for _, f := range InferOwnership(m).Functions {
				if (f.Name == "Bump" || f.Name == "Forward") && f.Parameters[0].Ownership != OwnershipBorrowMut {
					t.Fatal(element, kind, "mutation inference", f.Name)
				}
			}
			encoded, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, kind, err)
			}
			decoded, err := Decode(encoded)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(encoded, again) {
				t.Fatal("mutable field transport", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(element, kind, err)
			}
			if !strings.Contains(string(cpp), "& p0") || !strings.Contains(string(cpp), ".write(") {
				t.Fatal("mutation must retain native references and existing storage")
			}
		}
	}
}

func TestOwnerMutableProjectionsFlow(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		edit       func(*Module)
	}{
		{"readonly local", "read-only local", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
		{"readonly record parameter", "read-only borrow", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipBorrow }},
		{"temporary direct", "existing owning record", func(m *Module) {
			e := m.Functions[2].Body[1].Value
			e.Arguments[0] = projectedField(*m.Functions[2].Body[0].Value, "owner", e.Arguments[0].Type)
		}},
		{"after transfer", "used after consume", func(m *Module) {
			f := &m.Functions[2]
			f.Body = append(f.Body[:1], ownedDeclare("taken", ownedVar("r", f.Body[0].Type)), f.Body[1], f.Body[2])
		}},
		{"borrowed return", "cannot be consumed", func(m *Module) {
			f := &m.Functions[0]
			f.Result = f.Parameters[0].Type
			f.Parameters[0].Ownership = OwnershipBorrowMut
			f.Body = []Statement{ownedReturn(ownedVar("r", f.Result))}
		}},
		{"partial transfer", "partial moves", func(m *Module) {
			f := &m.Functions[2]
			field := f.Body[1].Value.Arguments[0]
			f.Body[1] = ownedDeclare("taken", field)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := mutableProjectionModule(TypeI64, "direct")
			tc.edit(&m)
			err := Validate(m)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v; want %q", err, tc.want)
			}
		})
	}
}

func TestOwnerMutableProjectionsAliasing(t *testing.T) {
	m := mutableProjectionModule(TypeI64, "direct")
	typ := m.Functions[0].Parameters[0].Type
	owner := OwnedScalarType(TypeI64)
	r := ownedVar("r", typ)
	field := projectedField(r, "owner", owner)
	other := projectedField(r, "other", owner)
	functions := functionMap(InferOwnership(m))
	functions["pair"] = Function{Symbol: "pair", Result: TypeI64, Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipBorrowMut}, {Name: "q", Type: owner, Ownership: OwnershipBorrow}}}
	functions["mutate"] = Function{Symbol: "mutate", Result: TypeI64, Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipBorrowMut}}}
	for _, e := range []Expression{
		ownedCall("pair", TypeI64, field, field), ownedCall("pair", TypeI64, field, other),
		effectBinary("+", TypeI64, ownedCall("mutate", TypeI64, field), ownedRead(other)),
		ownedWrite(field, ownedCall("mutate", TypeI64, other)),
	} {
		flow := ownershipFlow{types: map[string]Type{"r": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if err := validateOwnershipValue(e, &flow, functions); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
			t.Fatal("overlapping whole-record borrow accepted", err)
		}
	}
	// Payload reads complete before the stable field receiver is changed.
	e := ownedWrite(field, ownedRead(other))
	flow := ownershipFlow{types: map[string]Type{"r": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(e, &flow, functions); err != nil {
		t.Fatal("ordered RHS read rejected", err)
	}
	if flow.moved["r"] {
		t.Fatal("mutable field borrow consumed its record")
	}
}

func TestOwnerMutableTemporaryProjection(t *testing.T) {
	m := mutableProjectionModule(TypeI64, "direct")
	e := m.Functions[0].Body[0].Value
	e.Arguments[0] = projectedField(*m.Functions[2].Body[0].Value, "owner", e.Arguments[0].Type)
	if err := Validate(m); err != nil {
		t.Fatal("temporary field call", err)
	}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal("temporary field emission", err)
	}
}
