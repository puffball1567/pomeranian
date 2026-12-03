package kir

import (
	"bytes"
	"strings"
	"testing"
)

func snapshotFieldModule() Module {
	m := snapshotCallModule()
	record := m.Functions[0].Parameters[0].Type
	box := OwnedScalarType(TypeU32)
	input := ownedVar("input", box)
	r := ownedVar("r", record)
	field := projectedField(r, "p", box)
	m.Functions[4] = Function{Name: "Set", Symbol: "set", Parameters: []Value{{Name: "r", Type: record, NoConsume: true}, {Name: "input", Type: box}, {Name: "n", Type: TypeU32}}, Result: TypeVoid, Body: []Statement{ownedDiscard(ownedWrite(input, ownedVar("n", TypeU32))), ownedDiscard(ownedWrite(field, ownedRead(input)))}}
	other := ownedDeclare("other", *m.Functions[2].Body[0].Value)
	arg := projectedField(ownedVar("other", record), "p", box)
	call := ownedCall("set", TypeVoid, r, arg, ownedCall("read", TypeU32, r))
	call.SnapshotArguments = true
	m.Functions[2].Body = append(m.Functions[2].Body[:1], other, ownedDiscard(call), m.Functions[2].Body[2])
	return m
}

func TestSnapshotOwnerFieldsTransport(t *testing.T) {
	m := snapshotFieldModule()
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
		t.Fatal("unstable owner-field transport", err)
	}
	f := n.Functions[4]
	if !f.Parameters[0].NoConsume || f.Parameters[0].Ownership != OwnershipBorrowMut || f.Parameters[1].Ownership != OwnershipBorrowMut {
		t.Fatal("field and receiver mutation contracts changed", f.Parameters)
	}
	cpp, err := EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	code := string(cpp)
	bind, value := strings.Index(code, "auto& kir_snapshot1 = kir_root1.F1;"), strings.Index(code, "auto kir_snapshot2 = ")
	if bind < 0 || value < 0 || bind < value || strings.Contains(code, "std::move(kir_snapshot1)") {
		t.Fatal("field must bind by reference after complete values", code)
	}
}

func TestSnapshotOwnerFieldsCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		edit       func(*Module)
	}{
		{"readonly source", "read-only local", func(m *Module) { m.Functions[2].Body[1].ReadOnly = true }},
		{"readonly receiver", "read-only local", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
		{"receiver alias", "incompatible", func(m *Module) {
			m.Functions[2].Body[2].Value.Arguments[1].Arguments[0].Name = "r"
		}},
		{"moved source", "used after consume", func(m *Module) {
			call := m.Functions[2].Body[2].Value
			typ := call.Arguments[1].Arguments[0].Type
			call.Arguments[2] = ownedCall("read", TypeU32, ownedCall("pass", typ, ownedVar("other", typ)))
		}},
		{"partial transfer", "argument snapshots", func(m *Module) {
			m.Functions[4].Parameters[1].Ownership = OwnershipConsume
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := snapshotFieldModule()
			tc.edit(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal("field borrow weakened ownership validation", err)
			}
		})
	}
}

func TestSnapshotOwnerFieldsArrayAndRootAliases(t *testing.T) {
	self := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	for _, typ := range []Type{OwnedScalarType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64))} {
		record := RecordType([]RecordField{{"first", typ}, {"second", typ}})
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			f := Function{Symbol: "pair", Parameters: []Value{{Name: "self", Type: self, NoConsume: true, Ownership: OwnershipBorrow}, {Name: "a", Type: typ, Ownership: mode}, {Name: "b", Type: typ, Ownership: OwnershipBorrow}}, Result: TypeI64}
			a := projectedField(ownedVar("source", record), "first", typ)
			b := projectedField(ownedVar("source", record), "second", typ)
			e := ownedCall("pair", TypeI64, ownedVar("self", self), a, b)
			e.SnapshotArguments = true
			fs := map[string]Function{"pair": f}
			if snapshotOwnerCall(e, fs) != (mode != OwnershipConsume) {
				t.Fatal("field consumption must remain excluded", typ, mode)
			}
			if mode == OwnershipConsume {
				continue
			}
			flow := ownershipFlow{types: map[string]Type{"self": self, "source": record}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
			err := validateOwnershipValue(e, &flow, fs)
			if mode == OwnershipBorrow && err != nil || mode == OwnershipBorrowMut && (err == nil || !strings.Contains(err.Error(), "incompatible")) {
				t.Fatal("fields share one whole-record alias root", typ, mode, err)
			}
		}
	}
}
