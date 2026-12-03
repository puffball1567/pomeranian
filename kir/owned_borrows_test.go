package kir

import (
	"encoding/json"
	"strings"
	"testing"
)

func ownedWrite(owner, value Expression) Expression {
	return Expression{Op: "owned-write", Type: TypeVoid, Arguments: []Expression{owner, value}}
}
func ownedDiscard(value Expression) Statement { return Statement{Op: "discard", Value: &value} }

func ownedBorrowModule() Module {
	m := smallOwnedModule()
	owner := OwnedScalarType(TypeU32)
	p, x := ownedVar("p", owner), ownedVar("x", owner)
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	m.Functions = append(m.Functions,
		Function{Name: "Bump", Symbol: "bump", Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeVoid, Body: []Statement{ownedDiscard(ownedWrite(p, effectBinary("+", TypeU32, ownedRead(p), one)))}},
		Function{Name: "Forward", Symbol: "forward", Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeVoid, Body: []Statement{ownedDiscard(ownedCall("bump", TypeVoid, p))}},
	)
	m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), ownedDiscard(ownedCall("forward", TypeVoid, x)), ownedReturn(ownedRead(x))}
	return m
}

func TestOwnedBorrowInferenceAndValidation(t *testing.T) {
	m := ownedBorrowModule()
	// Forward precedes Bump to check inference independent of declaration order.
	m.Functions[4], m.Functions[5] = m.Functions[5], m.Functions[4]
	for _, f := range InferOwnership(m).Functions {
		if f.Name == "Bump" || f.Name == "Forward" {
			if f.Parameters[0].Ownership != OwnershipBorrowMut {
				t.Fatalf("missing mutation effect: %+v", f)
			}
		}
		if f.Name == "Peek" && f.Parameters[0].Ownership != OwnershipBorrow {
			t.Fatal("read became mutable")
		}
		if f.Name == "Give" && f.Parameters[0].Ownership != OwnershipConsume {
			t.Fatal("transfer became borrow")
		}
	}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "kir_owned_scalar<std::uint32_t>&") || !strings.Contains(string(cpp), ".write(") {
		t.Fatal("mutation must use native references and existing storage")
	}
	// An explicit mutable contract may conservatively include a read-only body.
	m.Functions[0].Parameters[0].Ownership = OwnershipBorrowMut
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
}

func TestOwnedBorrowRejections(t *testing.T) {
	owner := OwnedScalarType(TypeU32)
	p, x := ownedVar("p", owner), ownedVar("x", owner)
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	for _, c := range []struct {
		name, want string
		edit       func(*Module)
	}{
		{"readonly direct", "read-only local", func(m *Module) {
			m.Functions[3].Body[0].ReadOnly = true
			m.Functions[3].Body[1] = ownedDiscard(ownedWrite(x, one))
		}},
		{"readonly forwarded", "read-only local", func(m *Module) { m.Functions[3].Body[0].ReadOnly = true }},
		{"readonly nested scope", "read-only local", func(m *Module) {
			m.Functions[3].Body[0].ReadOnly = true
			s := m.Functions[3].Body[1]
			m.Functions[3].Body[1] = Statement{Op: "block", Body: []Statement{s}}
		}},
		{"readonly replacement", "cannot rebind read-only", func(m *Module) {
			m.Functions[3].Body[0].ReadOnly = true
			m.Functions[3].Body[1] = ownedAssign("x", ownedNew(one))
		}},
		{"readonly parameter", "read-only borrow", func(m *Module) { m.Functions[4].Parameters[0].Ownership = OwnershipBorrow }},
		{"readonly parameter forwarding", "read-only borrow", func(m *Module) { m.Functions[5].Parameters[0].Ownership = OwnershipBorrow }},
		{"escaping mutable borrow", "cannot be consumed", func(m *Module) { f := &m.Functions[1]; f.Parameters[0].Ownership = OwnershipBorrowMut }},
		{"storing mutable borrow", "cannot be consumed", func(m *Module) { m.Functions[2].Parameters[0].Ownership = OwnershipBorrowMut }},
		{"write after move", "used after consume", func(m *Module) {
			f := &m.Functions[3]
			f.Body = append(f.Body[:1], ownedDeclare("y", x), ownedDiscard(ownedWrite(x, one)), ownedReturn(one))
		}},
		{"temporary direct write", "Box variable", func(m *Module) { m.Functions[3].Body[1] = ownedDiscard(ownedWrite(ownedNew(one), one)) }},
		{"wrong result", "void result", func(m *Module) { e := ownedWrite(x, one); e.Type = TypeU32; m.Functions[3].Body[1] = ownedDiscard(e) }},
		{"missing receiver", "two arguments", func(m *Module) { e := ownedWrite(x, one); e.Arguments = nil; m.Functions[3].Body[1] = ownedDiscard(e) }},
		{"wrong payload", "matching scalar payload", func(m *Module) {
			m.Functions[3].Body[1] = ownedDiscard(ownedWrite(x, Expression{Op: "constant", Type: TypeBool, Value: "true"}))
		}},
		{"overflowing constant", "outside u32", func(m *Module) {
			m.Functions[3].Body[1] = ownedDiscard(ownedWrite(x, Expression{Op: "constant", Type: TypeConstInt, Value: "4294967296"}))
		}},
		{"readonly on nondeclaration", "readOnly requires", func(m *Module) { m.Functions[3].Body[1].ReadOnly = true }},
		{"nested exclusive RHS", "incompatible within one expression", func(m *Module) { m.Functions[3].Body[1] = ownedDiscard(ownedWrite(x, ownedCall("drain", TypeU32, x))) }},
		{"mutable alias pair", "incompatible within one expression", func(m *Module) {
			f := m.Functions[4]
			f.Name = "Two"
			f.Symbol = "two"
			f.Parameters = append(f.Parameters, Value{Name: "q", Type: owner, Ownership: OwnershipBorrow})
			m.Functions = append(m.Functions, f)
			m.Functions[3].Body[1] = ownedDiscard(ownedCall("two", TypeVoid, x, x))
		}},
		{"write readonly projection", "read-only local", func(m *Module) {
			record := RecordType([]RecordField{{Name: "p", Type: owner}})
			r := Expression{Op: "record-new", Type: record, Fields: []string{"p"}, Arguments: []Expression{ownedNew(one)}}
			f := &m.Functions[3]
			f.Body[0] = ownedDeclare("r", r)
			f.Body[0].ReadOnly = true
			field := Expression{Op: "record-field", Name: "p", Type: owner, Arguments: []Expression{ownedVar("r", record)}}
			f.Body[1] = ownedDiscard(ownedWrite(field, one))
			f.Body[2] = ownedReturn(one)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := ownedBorrowModule()
			c.edit(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error=%v, want %q", err, c.want)
			}
			if out, err := EmitCPP(m); err == nil || len(out) != 0 {
				t.Fatal("emitter bypassed ownership rejection")
			}
		})
	}
	// Consume outranks mutation when a function writes and then returns its owner.
	m := ownedBorrowModule()
	m.Functions[1].Body = append([]Statement{ownedDiscard(ownedWrite(p, one))}, m.Functions[1].Body...)
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if InferOwnership(m).Functions[1].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("mutating return must consume, not leak a borrow")
	}
}

func TestOwnedBorrowReadOnlyRoundTripAndTransfer(t *testing.T) {
	m := ownedBorrowModule()
	f := &m.Functions[3]
	f.Body[0].ReadOnly = true
	owner := OwnedScalarType(TypeU32)
	f.Body = append(f.Body[:1], ownedDeclare("y", ownedVar("x", owner)), ownedDiscard(ownedCall("forward", TypeVoid, ownedVar("y", owner))), ownedReturn(ownedRead(ownedVar("y", owner))))
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !roundTrip.Functions[3].Body[0].ReadOnly {
		t.Fatal("serialized KIR lost const policy")
	}
	if err := Validate(roundTrip); err != nil {
		t.Fatal("readonly bindings must still permit ownership transfer:", err)
	}
}

func TestOwnedBorrowTemporaryCall(t *testing.T) {
	m := ownedBorrowModule()
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	m.Functions[3].Body[1] = ownedDiscard(ownedCall("forward", TypeVoid, ownedNew(one)))
	if err := Validate(m); err != nil {
		t.Fatal("independent temporary mutable borrow rejected", err)
	}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
}
