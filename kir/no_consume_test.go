package kir

import (
	"bytes"
	"strings"
	"testing"
)

func noConsumeModule() Module {
	m := ownedRecordModule()
	m.Functions[0].Parameters[0].NoConsume = true
	typ := m.Functions[0].Parameters[0].Type
	field := Expression{Op: "record-field", Name: "p", Type: OwnedScalarType(TypeU32), Arguments: []Expression{ownedVar("r", typ)}}
	write := ownedWrite(field, effectConstant(42))
	m.Functions = append(m.Functions, Function{Name: "Write", Symbol: "write", Parameters: []Value{{Name: "r", Type: typ, NoConsume: true}}, Result: TypeVoid, Body: []Statement{{Op: "discard", Value: &write}}})
	return m
}

func TestNoConsumeInferenceAndTransport(t *testing.T) {
	m := noConsumeModule()
	typ := m.Functions[0].Parameters[0].Type
	// Mutation must propagate through a recursive strongly connected component.
	for _, edge := range [][2]string{{"a", "b"}, {"b", "c"}, {"c", "a"}} {
		call := ownedCall(edge[1], TypeVoid, ownedVar("r", typ))
		body := []Statement{{Op: "discard", Value: &call}}
		if edge[0] == "c" {
			w := ownedCall("write", TypeVoid, ownedVar("r", typ))
			body = append(body, Statement{Op: "discard", Value: &w})
		}
		m.Functions = append(m.Functions, Function{Name: edge[0], Symbol: edge[0], Parameters: []Value{{Name: "r", Type: typ, NoConsume: true}}, Result: TypeVoid, Body: body})
	}
	resolved := InferOwnership(m)
	for i, fn := range resolved.Functions {
		if len(fn.Parameters) == 0 {
			continue
		}
		want := OwnershipBorrowMut
		if i == 0 {
			want = OwnershipBorrow
		}
		if i == 1 {
			want = OwnershipConsume
		}
		if fn.Parameters[0].Ownership != want {
			t.Fatalf("%s: got %s, want %s", fn.Name, fn.Parameters[0].Ownership, want)
		}
	}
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
		t.Fatal("unstable noConsume transport", err)
	}
	if !decoded.Functions[0].Parameters[0].NoConsume || !decoded.Functions[3].Parameters[0].NoConsume {
		t.Fatal("lost nonconsumption contract")
	}
}

func TestNoConsumeRejectsTransferAndRebinding(t *testing.T) {
	for _, test := range []struct {
		name, want string
		change     func(*Module)
	}{
		{"return", "cannot be consumed", func(m *Module) { m.Functions[1].Parameters[0].NoConsume = true }},
		{"store", "cannot be consumed", func(m *Module) {
			f := &m.Functions[0]
			v := ownedVar("r", f.Parameters[0].Type)
			f.Body = append([]Statement{ownedDeclare("taken", v)}, f.Body...)
		}},
		{"consuming call", "consuming parameter", func(m *Module) {
			f := &m.Functions[0]
			v := ownedCall("pass", f.Parameters[0].Type, ownedVar("r", f.Parameters[0].Type))
			f.Body = append([]Statement{ownedDeclare("taken", v)}, f.Body...)
		}},
		{"rebind", "cannot rebind borrowed parameter", func(m *Module) {
			f := &m.Functions[0]
			v := m.Functions[2].Body[0].Value
			f.Body = append([]Statement{{Op: "assign", Name: "r", Type: f.Parameters[0].Type, Value: v}}, f.Body...)
		}},
		{"explicit consume", "noConsume", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipConsume }},
		{"explicit value", "noConsume", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipValue }},
		{"scalar", "noConsume", func(m *Module) {
			m.Functions = append(m.Functions, Function{Name: "scalar", Symbol: "scalar", Parameters: []Value{{Name: "n", Type: TypeU32, NoConsume: true}}, Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(0))}})
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := noConsumeModule()
			test.change(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %s", err, test.want)
			}
		})
	}
}

func TestNoConsumeExplicitBorrowCapability(t *testing.T) {
	m := noConsumeModule()
	m.Functions[3].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "borrow") {
		t.Fatalf("explicit readonly contract admitted mutation: %v", err)
	}
	m.Functions[3].Parameters[0].Ownership = OwnershipBorrowMut
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	// A conservative explicit exclusive borrow is valid even for a read-only body.
	m.Functions[0].Parameters[0].Ownership = OwnershipBorrowMut
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
}
