package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestSnapshotTemporaryFieldsModes(t *testing.T) {
	self := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	for _, typ := range []Type{OwnedScalarType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64))} {
		root := RecordType([]RecordField{{"owner", typ}, {"spare", typ}})
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			for _, freshReceiver := range []bool{false, true} {
				fs := map[string]Function{
					"use":   {Symbol: "use", Parameters: []Value{{Name: "self", Type: self, NoConsume: true, Ownership: OwnershipBorrowMut}, {Name: "input", Type: typ, Ownership: mode}, {Name: "n", Type: TypeI64, Ownership: OwnershipValue}}, Result: TypeI64},
					"fresh": {Symbol: "fresh", Result: root}, "make": {Symbol: "make", Result: self}, "step": {Symbol: "step", Result: TypeI64},
				}
				for _, base := range []Expression{ownedCall("fresh", root), selectValue(effectBool(true), ownedVar("input", root), ownedCall("fresh", root))} {
					e := ownedCall("use", TypeI64, ownedVar("self", self), projectedField(base, "owner", typ), ownedCall("step", TypeI64))
					e.SnapshotArguments = true
					if freshReceiver {
						e.Arguments[0] = ownedCall("make", self)
					}
					if !snapshotOwnerCall(e, fs) {
						t.Fatal("temporary field rejected", typ, mode, freshReceiver)
					}
					flow := namedSnapshotFlow(self, root)
					if err := validateOwnershipValue(e, &flow, fs); err != nil || flow.moved["input"] != (base.Op == "select") {
						t.Fatal("temporary root transfers changed", mode, err, flow.moved)
					}
					code, err := emitCPPExpressionWithEffects(e, map[string]string{"self": "receiver", "input": "source"}, fs, map[string]bool{"step": true})
					rootAt, valueAt, fieldAt := strings.Index(code, "auto kir_root1 = "), strings.Index(code, "auto kir_snapshot2 = "), strings.Index(code, "auto& kir_snapshot1 = kir_root1.F0;")
					if err != nil || rootAt < 0 || valueAt < rootAt || fieldAt < valueAt || strings.Contains(code, "std::move(kir_snapshot1)") != (mode == OwnershipConsume) {
						t.Fatal("retain root first, select field late, move only at invocation", mode, err, code)
					}
				}
			}
		}
	}
}

func TestSnapshotTemporaryFieldsTransport(t *testing.T) {
	m := snapshotFieldModule()
	field := &m.Functions[2].Body[2].Value.Arguments[1]
	root := field.Arguments[0]
	field.Arguments[0] = ownedCall("pass", root.Type, root)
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
		t.Fatal("temporary field transport", err)
	}
	if _, err := EmitCPP(n); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotTemporaryFieldsTransfers(t *testing.T) {
	self := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	box := OwnedScalarType(TypeI64)
	fs := map[string]Function{
		"use":  {Symbol: "use", Parameters: []Value{{Name: "self", Type: self, Ownership: OwnershipBorrowMut, NoConsume: true}, {Name: "input", Type: box, Ownership: OwnershipConsume}, {Name: "n", Type: TypeI64, Ownership: OwnershipValue}}, Result: TypeI64},
		"pass": {Symbol: "pass", Parameters: []Value{{Name: "r", Type: self, Ownership: OwnershipConsume}}, Result: self},
		"read": {Symbol: "read", Parameters: []Value{{Name: "r", Type: self, Ownership: OwnershipBorrow}}, Result: TypeI64},
	}
	for _, receiverMoved := range []bool{false, true} {
		root := ownedVar("input", self)
		if receiverMoved {
			root.Name = "self"
		}
		field := projectedField(ownedCall("pass", self, root), "owner", box)
		call := ownedCall("use", TypeI64, ownedVar("self", self), field, ownedCall("read", TypeI64, root))
		call.SnapshotArguments = true
		flow := namedSnapshotFlow(self, self)
		if err := validateOwnershipValue(call, &flow, fs); err == nil || !strings.Contains(err.Error(), "used after consume") {
			t.Fatal("root transfer must precede later argument reads", err)
		}
		call.Arguments[2] = effectConstant(1)
		call.Arguments[2].Type = TypeI64
		flow = namedSnapshotFlow(self, self)
		if receiverMoved {
			if err := validateOwnershipValue(call, &flow, fs); err == nil || !strings.Contains(err.Error(), "used after consume") {
				t.Fatal("retained receiver must be rechecked", err)
			}
		} else {
			flow.modes["input"] = OwnershipBorrow
			if err := validateOwnershipValue(call, &flow, fs); err == nil || !strings.Contains(err.Error(), "borrowed value") {
				t.Fatal("borrowed root must not become independent ownership", err)
			}
			flow = namedSnapshotFlow(self, self)
			outer := effectBinary("+", TypeI64, call, ownedCall("read", TypeI64, root))
			if err := validateOwnershipValue(outer, &flow, fs); err == nil || !strings.Contains(err.Error(), "used after consume") {
				t.Fatal("temporary construction effects must remain visible outside the call", err)
			}
		}
	}
}
