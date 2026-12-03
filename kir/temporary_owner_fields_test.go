package kir

import (
	"strings"
	"testing"
)

func TestTemporaryOwnerFields(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		box := OwnedScalarType(element)
		record := RecordType([]RecordField{{"owner", box}, {"tag", TypeI64}})
		fresh := ownedCall("fresh", record)
		for _, base := range []Expression{fresh, selectValue(effectBool(true), ownedVar("a", record), fresh), ownedCall("pass", record, fresh)} {
			field := projectedField(base, "owner", box)
			for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
				fs := map[string]Function{"fresh": {Symbol: "fresh", Result: record}, "pass": {Symbol: "pass", Result: record, Parameters: []Value{{Name: "r", Type: record, Ownership: OwnershipConsume}}}, "use": {Symbol: "use", Result: TypeI64, Parameters: []Value{{Name: "p", Type: box, Ownership: mode}, {Name: "n", Type: TypeI64}}}, "step": {Symbol: "step", Result: TypeI64}}
				call := ownedCall("use", TypeI64, field, ownedCall("step", TypeI64))
				if !cppStableOwnerCallArguments(call, fs) {
					t.Fatal("field call admission", element, base.Op, mode)
				}
				flow := ownershipFlow{types: map[string]Type{"a": record}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{"a": true}, references: map[string]referenceOrigins{}}
				err := validateOwnershipValue(call, &flow, fs)
				if err != nil {
					t.Fatal("field borrow rejected", element, base.Op, mode, err)
				}
				if flow.moved["a"] != (base.Op == "select") {
					t.Fatal("selected source transfer lost")
				}
				code, err := emitCPPExpressionWithEffects(call, map[string]string{"a": "source"}, fs, map[string]bool{"step": true})
				if err != nil || !strings.Contains(code, "auto& kir_operand0 = (kir_ordered0).F0;") || strings.Contains(code, "return use(std::move(kir_operand0)") != (mode == OwnershipConsume) {
					t.Fatal("whole-record retention lost", err, code)
				}
				if !stableOwnerValueOperand(call) {
					t.Fatal("nested scalar field call rejected")
				}
			}
		}
	}
}

func TestTemporaryOwnerFieldAliases(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	record := RecordType([]RecordField{{"owner", box}})
	a := ownedVar("a", record)
	selected := projectedField(selectValue(effectBool(true), a, ownedCall("fresh", record)), "owner", box)
	fs := map[string]Function{"fresh": {Symbol: "fresh", Result: record}, "observe": {Symbol: "observe", Result: TypeI64, Parameters: []Value{{Name: "r", Type: record, Ownership: OwnershipBorrow}}}, "update": {Symbol: "update", Result: TypeI64, Parameters: []Value{{Name: "p", Type: box, Ownership: OwnershipBorrowMut}, {Name: "n", Type: TypeI64}}}}
	call := ownedCall("update", TypeI64, selected, ownedCall("observe", TypeI64, a))
	flow := ownershipFlow{types: map[string]Type{"a": record}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(call, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
		t.Fatal("selected field bypassed source exclusivity", err)
	}
	call.Arguments[1] = Expression{Op: "constant", Type: TypeI64, Value: "1"}
	flow.modes["a"] = OwnershipBorrow
	if err := validateOwnershipValue(call, &flow, fs); err == nil || !strings.Contains(err.Error(), "borrowed value") {
		t.Fatal("temporary field selection transferred a borrowed source", err)
	}
}
