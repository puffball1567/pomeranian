package kir

import (
	"bytes"
	"strings"
	"testing"
)

func capturedSnapshotModule() Module {
	m := orderedOwnerModule(false)
	typ := m.Functions[0].Parameters[0].Type
	a, b := ownedVar("a", typ), ownedVar("b", typ)
	m.Functions = append(m.Functions, Function{Name: "Both", Symbol: "both", Parameters: []Value{
		{Name: "prefix", Type: TypeU32}, {Name: "a", Type: typ, NoConsume: true}, {Name: "b", Type: typ, NoConsume: true}, {Name: "n", Type: TypeU32},
	}, Result: TypeU32, Body: []Statement{ownedDiscard(ownedCall("write", TypeVoid, a)), ownedDiscard(ownedCall("write", TypeVoid, b)), ownedReturn(ownedVar("n", TypeU32))}})
	init := *m.Functions[2].Body[0].Value
	r, s := ownedVar("r", typ), ownedVar("s", typ)
	n := effectBinary("+", TypeU32, ownedCall("before", TypeU32, r, effectConstant(42)), ownedCall("before", TypeU32, s, effectConstant(11)))
	call := ownedCall("both", TypeU32, effectConstant(9), r, s, n)
	call.SnapshotArguments = true
	m.Functions[2].Body = append(m.Functions[2].Body[:1], ownedDeclare("s", init), ownedReturn(call))
	return m
}

func TestCapturedSnapshotTransport(t *testing.T) {
	m := capturedSnapshotModule()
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
		t.Fatal("captured snapshot transport", err)
	}
	e := *n.Functions[2].Body[2].Value
	if !e.SnapshotArguments || !snapshotCapturedCall(e, functionMap(InferOwnership(n))) {
		t.Fatal("lost multi-receiver snapshot contract")
	}
	if _, err := EmitCPP(n); err != nil {
		t.Fatal(err)
	}
}

func TestCapturedSnapshotOwnershipGuards(t *testing.T) {
	for _, c := range []struct {
		name, want string
		change     func(*Module)
	}{
		{"unmarked", "incompatible", func(m *Module) { m.Functions[2].Body[2].Value.SnapshotArguments = false }},
		{"mutable aliases", "incompatible", func(m *Module) { m.Functions[2].Body[2].Value.Arguments[2] = m.Functions[2].Body[2].Value.Arguments[1] }},
		{"readonly root", "read-only", func(m *Module) { m.Functions[2].Body[1].ReadOnly = true }},
		{"moved receiver", "used after consume", func(m *Module) {
			e := m.Functions[2].Body[2].Value
			typ := e.Arguments[1].Type
			e.Arguments[3] = ownedCall("read", TypeU32, ownedCall("pass", typ, e.Arguments[1]))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := capturedSnapshotModule()
			c.change(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatal("captured receiver guard", err, c.want)
			}
		})
	}
}

func TestCapturedSnapshotRejectsCapabilities(t *testing.T) {
	m := InferOwnership(capturedSnapshotModule())
	e := *m.Functions[2].Body[2].Value
	fs := functionMap(m)
	for _, typ := range []Type{ScalarRefType(TypeU32), RecordType([]RecordField{{"view", ScalarRefType(TypeU32)}})} {
		f := fs[e.Target]
		f.Parameters = append([]Value(nil), f.Parameters...)
		f.Parameters[0].Type = typ
		x := e
		x.Arguments = append([]Expression(nil), e.Arguments...)
		x.Arguments[0].Type = typ
		if snapshotCapturedCall(x, map[string]Function{x.Target: f}) {
			t.Fatal("borrowed capability became an independent snapshot", typ)
		}
	}
	f := fs[e.Target]
	f.Parameters = append([]Value(nil), f.Parameters...)
	for i := range f.Parameters {
		f.Parameters[i].NoConsume = false
	}
	if snapshotCapturedCall(e, map[string]Function{e.Target: f}) {
		t.Fatal("snapshot anchor lost its nonconsumption contract")
	}
}

func TestCapturedSnapshotEnclosingConflict(t *testing.T) {
	m := InferOwnership(capturedSnapshotModule())
	fs := functionMap(m)
	e := *m.Functions[2].Body[2].Value
	r := e.Arguments[1]
	typ := r.Type
	fs["outer"] = Function{Name: "Outer", Symbol: "outer", Parameters: []Value{{Name: "r", Type: typ, Ownership: OwnershipBorrowMut, NoConsume: true}, {Name: "n", Type: TypeU32, Ownership: OwnershipValue}}, Result: TypeU32}
	outer := ownedCall("outer", TypeU32, r, e)
	flow := ownershipFlow{types: map[string]Type{"r": typ, "s": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(outer, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("enclosing receiver conflict disappeared", err)
	}
}

func TestCapturedSnapshotReadonlyAliases(t *testing.T) {
	m := capturedSnapshotModule()
	f := &m.Functions[len(m.Functions)-1]
	f.Body = []Statement{ownedReturn(effectBinary("+", TypeU32, ownedCall("read", TypeU32, ownedVar("a", f.Parameters[1].Type)), ownedCall("read", TypeU32, ownedVar("b", f.Parameters[2].Type))))}
	e := m.Functions[2].Body[2].Value
	e.Arguments[2] = e.Arguments[1]
	if err := Validate(m); err != nil {
		t.Fatal("compatible final readonly aliases rejected", err)
	}
}
