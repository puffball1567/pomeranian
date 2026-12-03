package kir

import (
	"strings"
	"testing"
)

func TestOwnerCallTemporaries(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	box := OwnedScalarType(TypeI64)
	record := RecordType([]RecordField{{"owner", box}, {"tag", TypeI64}})
	for _, fresh := range []Expression{ownedNew(one), {Op: "bounded-new", Type: BoundedBoxType(TypeI64), Arguments: []Expression{one}}, {Op: "record-new", Type: record, Arguments: []Expression{ownedNew(one), one}}, ownedCall("fresh", record)} {
		typ := fresh.Type
		for _, arg := range []Expression{fresh, selectValue(effectBool(true), ownedVar("source", typ), fresh), ownedCall("pass", typ, fresh)} {
			for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
				fs := map[string]Function{"fresh": {Symbol: "fresh", Result: record}, "pass": {Symbol: "pass", Parameters: []Value{{Name: "p", Type: typ, Ownership: OwnershipConsume}}, Result: typ}, "use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: typ, Ownership: mode}, {Name: "n", Type: TypeI64}}, Result: TypeI64}, "step": {Symbol: "step", Result: TypeI64}}
				call := ownedCall("use", TypeI64, arg, ownedCall("step", TypeI64))
				if !cppStableOwnerCallArguments(call, fs) {
					t.Fatal("independent argument rejected", typ, arg.Op, mode)
				}
				code, err := emitCPPExpressionWithEffects(call, map[string]string{"source": "source"}, fs, map[string]bool{"step": true})
				if err != nil || !strings.Contains(code, "auto& kir_operand0 = kir_ordered0;") {
					t.Fatal("temporary not anchored", typ, arg.Op, mode, err, code)
				}
				if strings.Contains(code, "return use(std::move(kir_operand0)") != (mode == OwnershipConsume) {
					t.Fatal("final call mode lost", mode, code)
				}
				flow := ownershipFlow{types: map[string]Type{"source": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
				if err := validateOwnershipValue(call, &flow, fs); err != nil {
					t.Fatal("ownership rejected", typ, arg.Op, mode, err)
				}
				if flow.moved["source"] != (arg.Op == "select") {
					t.Fatal("selected source transfer lost", flow.moved)
				}
			}
		}
	}
	for _, receiver := range []Expression{ownedNew(one), ownedCall("fresh", box), projectedField(ownedCall("record", record), "owner", box)} {
		read := ownedRead(receiver)
		if !scalarBoxSnapshotOperand(read) || !cppValueSequenceArgument(read) || !stableOwnerValueOperand(read) || !cppOrderedOperand(read) {
			t.Fatal("independent scalar snapshot rejected", receiver.Op)
		}
	}
	for _, typ := range []Type{ScalarRefType(TypeI64), SharedBoxType(TypeI64), TaskType(TypeI64), ChannelType(TypeI64)} {
		if ownerCallRValue(ownedCall("fresh", box, ownedVar("resource", typ))) {
			t.Fatal("unsupported lifetime admitted", typ)
		}
	}
	if ownerCallRValue(projectedField(ownedCall("record", record), "owner", box)) {
		t.Fatal("partial owner transfer admitted")
	}
}
