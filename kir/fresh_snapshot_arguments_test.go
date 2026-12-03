package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFreshSnapshotOwnerModes(t *testing.T) {
	receiverType := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	for _, typ := range []Type{OwnedScalarType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64)), receiverType, BoundedBoxType(TypeI64), NativeObjectType("native.hpp", "Native")} {
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			fs := map[string]Function{"make": {Symbol: "make_value", Result: typ}, "use": {Symbol: "use_value", Parameters: []Value{{Name: "self", Type: receiverType, Ownership: OwnershipBorrow, NoConsume: true}, {Name: "input", Type: typ, Ownership: mode}}, Result: TypeI64}}
			e := ownedCall("use", TypeI64, ownedVar("self", receiverType), ownedCall("make", typ))
			e.SnapshotArguments = true
			if !snapshotOwnerCall(e, fs) {
				t.Fatal("fresh owner shape rejected", typ, mode)
			}
			flow := ownershipFlow{types: map[string]Type{"self": receiverType}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
			if err := validateOwnershipValue(e, &flow, fs); err != nil {
				t.Fatal(typ, mode, err)
			}
			if flow.moved["self"] {
				t.Fatal("receiver was transferred")
			}
			cpp, err := emitCPPExpressionWithEffects(e, map[string]string{"self": "receiver"}, fs, map[string]bool{})
			if err != nil {
				t.Fatal(err)
			}
			moved := strings.Contains(cpp, "use_value(kir_receiver, std::move(kir_snapshot1))")
			if moved != (mode == OwnershipConsume) {
				t.Fatal("temporary borrow/consume changed", typ, mode, cpp)
			}
		}
	}
}

func freshSnapshotModule() Module {
	m := noConsumeModule()
	typ := m.Functions[0].Parameters[0].Type
	box := OwnedScalarType(TypeU32)
	incoming := ownedVar("incoming", box)
	m.Functions = append(m.Functions, Function{Name: "Adopt", Symbol: "adopt", Parameters: []Value{{Name: "r", Type: typ, NoConsume: true}, {Name: "incoming", Type: box}}, Result: TypeVoid, Body: []Statement{{Op: "record-set", Name: "r", Type: typ, Fields: []string{"p"}, Value: &incoming}}})
	receiver := ownedVar("r", typ)
	e := ownedCall("adopt", TypeVoid, receiver, ownedNew(ownedCall("read", TypeU32, receiver)))
	e.SnapshotArguments = true
	m.Functions[2].Body = append(m.Functions[2].Body[:1], ownedDiscard(e), m.Functions[2].Body[1])
	return m
}
func TestFreshSnapshotOwnershipAndTransport(t *testing.T) {
	m := freshSnapshotModule()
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
		t.Fatal("fresh owner transport", err)
	}
	if !decoded.Functions[4].Parameters[0].NoConsume || decoded.Functions[4].Parameters[1].Ownership != OwnershipConsume {
		t.Fatal("ownership contracts changed")
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want string
		change     func(*Module)
	}{
		{"named owner reuse", "used after consume", func(m *Module) {
			box := OwnedScalarType(TypeU32)
			decl := ownedDeclare("incoming", ownedNew(effectConstant(42)))
			call := m.Functions[2].Body[1]
			call.Value.Arguments[1] = ownedVar("incoming", box)
			m.Functions[2].Body = append(m.Functions[2].Body[:1], decl, call, m.Functions[2].Body[2])
			m.Functions[2].Body[3] = ownedReturn(ownedRead(ownedVar("incoming", box)))
		}},
		{"partial field", "argument snapshots", func(m *Module) {
			typ := m.Functions[0].Parameters[0].Type
			m.Functions[2].Body[1].Value.Arguments[1] = Expression{Op: "record-field", Name: "p", Type: OwnedScalarType(TypeU32), Arguments: []Expression{ownedVar("r", typ)}}
		}},
		{"receiver consumed by factory", "used after consume", func(m *Module) {
			typ := m.Functions[0].Parameters[0].Type
			m.Functions[2].Body[1].Value.Arguments[1] = ownedNew(ownedCall("read", TypeU32, ownedCall("pass", typ, ownedVar("r", typ))))
		}},
		{"readonly receiver", "read-only local", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := freshSnapshotModule()
			tc.change(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
		})
	}
}

func TestFreshSnapshotRejectsNonownersAndViews(t *testing.T) {
	for _, typ := range []Type{ScalarRefType(TypeI64), SharedBoxType(TypeI64), TaskType(TypeI64), ChannelType(TypeI64), TypeString} {
		if materializedSnapshotOwner(ownedCall("make", typ)) {
			t.Fatal("non-independent lifetime admitted", typ)
		}
	}
	box := OwnedScalarType(TypeI64)
	for _, e := range []Expression{ownedVar("source", box), {Op: "record-field", Type: box, Name: "owner"}, {Op: "intrinsic", Type: box, Intrinsic: CPPMoveIntrinsic}} {
		if materializedSnapshotOwner(e) {
			t.Fatal("unstaged owner source admitted", e.Op)
		}
	}
}
