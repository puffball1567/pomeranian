package kir

import (
	"bytes"
	"strings"
	"testing"
)

func snapshotCallModule() Module {
	m := noConsumeModule()
	typ := m.Functions[0].Parameters[0].Type
	receiver := ownedVar("r", typ)
	field := Expression{Op: "record-field", Type: OwnedScalarType(TypeU32), Name: "p", Arguments: []Expression{receiver}}
	write := ownedWrite(field, ownedVar("n", TypeU32))
	m.Functions = append(m.Functions, Function{Name: "Set", Symbol: "set", Parameters: []Value{{Name: "r", Type: typ, NoConsume: true}, {Name: "n", Type: TypeU32}}, Result: TypeVoid, Body: []Statement{ownedDiscard(write)}})
	call := ownedCall("set", TypeVoid, receiver, ownedCall("read", TypeU32, receiver))
	call.SnapshotArguments = true
	m.Functions[2].Body = append(m.Functions[2].Body[:1], ownedDiscard(call), m.Functions[2].Body[1])
	return m
}

func TestSnapshotOwnerCallValidationAndTransport(t *testing.T) {
	m := snapshotCallModule()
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
		t.Fatal("snapshot transport", err)
	}
	if !decoded.Functions[2].Body[1].Value.SnapshotArguments {
		t.Fatal("lost snapshot contract")
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	// The same unmarked KIR retains its ordinary call alias restrictions.
	m.Functions[2].Body[1].Value.SnapshotArguments = false
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("unmarked alias admitted", err)
	}
}
func TestSnapshotOwnerCallRetainsOwnershipChecks(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		change     func(*Module)
	}{
		{"const receiver", "read-only local", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
		{"consumed during argument", "used after consume", func(m *Module) {
			typ := m.Functions[0].Parameters[0].Type
			arg := ownedCall("read", TypeU32, ownedCall("pass", typ, ownedVar("r", typ)))
			m.Functions[2].Body[1].Value.Arguments[1] = arg
		}},
		{"unretained receiver", "argument snapshots", func(m *Module) { m.Functions[4].Parameters[0].NoConsume = false }},
		{"field receiver", "argument snapshots", func(m *Module) {
			v := m.Functions[2].Body[1].Value.Arguments[0]
			v.Op, v.Name = "record-field", "nested"
			m.Functions[2].Body[1].Value.Arguments[0] = v
		}},
		{"wrong operation", "argument snapshots", func(m *Module) { m.Functions[2].Body[1].Value.Op = "indirect-call" }},
		{"owner field aliases receiver", "incompatible", func(m *Module) {
			typ := m.Functions[0].Parameters[0].Type
			field := Expression{Op: "record-field", Name: "p", Type: OwnedScalarType(TypeU32), Arguments: []Expression{ownedVar("r", typ)}}
			m.Functions[4].Parameters = append(m.Functions[4].Parameters, Value{Name: "extra", Type: field.Type})
			m.Functions[2].Body[1].Value.Arguments = append(m.Functions[2].Body[1].Value.Arguments, field)
		}},
		{"readonly borrow body", "borrow", func(m *Module) { m.Functions[4].Parameters[0].Ownership = OwnershipBorrow }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := snapshotCallModule()
			tc.change(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
		})
	}
}

func TestSnapshotOwnerCallKeepsEnclosingConflicts(t *testing.T) {
	m := InferOwnership(snapshotCallModule())
	fs := functionMap(m)
	typ := m.Functions[0].Parameters[0].Type
	r := ownedVar("r", typ)
	mutate := ownedCall("set", TypeVoid, r, ownedCall("read", TypeU32, r))
	mutate.SnapshotArguments = true
	// Return a value so the staged call can participate in a larger expression.
	f := fs["set"]
	f.Result = TypeU32
	fs["set"] = f
	mutate.Type = TypeU32
	value := effectBinary("+", TypeU32, mutate, ownedCall("read", TypeU32, r))
	// Value operands now finish their borrows in order. An enclosing ordinary
	// call still holds its receiver across those operands and must reject it.
	fs["outer"] = Function{Name: "Outer", Symbol: "outer", Parameters: []Value{
		{Name: "r", Type: typ, Ownership: OwnershipBorrowMut, NoConsume: true},
		{Name: "n", Type: TypeU32, Ownership: OwnershipValue},
	}, Result: TypeU32}
	expression := ownedCall("outer", TypeU32, r, value)
	flow := ownershipFlow{types: map[string]Type{"r": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(expression, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("enclosing alias lost", err)
	}
}
