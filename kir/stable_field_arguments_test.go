package kir

import (
	"strings"
	"testing"
)

func TestStableFieldArguments(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		owner := OwnedScalarType(element)
		record := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}})
		field := projectedField(ownedVar("r", record), "owner", owner)
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			fs := map[string]Function{"use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: owner, Ownership: mode}, {Name: "n", Type: TypeI64}}, Result: TypeI64}, "step": {Symbol: "step", Result: TypeI64}}
			e := ownedCall("use", TypeI64, field, ownedCall("step", TypeI64))
			if cppStableOwnerCallArguments(e, fs) != (mode != OwnershipConsume) {
				t.Fatal("field staging must retain borrows and forbid partial moves", element, mode)
			}
			if mode == OwnershipConsume {
				continue
			}
			code, err := emitCPPExpressionWithEffects(e, map[string]string{"r": "record"}, fs, map[string]bool{"step": true})
			if err != nil || !strings.Contains(code, "auto& kir_operand0 = (record).F0;") || strings.Contains(code, "std::move(kir_operand0)") {
				t.Fatal("field borrow lost its existing storage", element, mode, err, code)
			}
			if !stableOwnerValueOperand(ownedCall("use", TypeI64, field, ownedCall("step", TypeI64))) {
				t.Fatal("independent field snapshot rejected")
			}
		}
		for _, base := range []Expression{ownedCall("fresh", record), selectValue(effectBool(true), ownedVar("r", record), ownedVar("s", record))} {
			projected := projectedField(base, "owner", owner)
			if stableOwnerFieldArgument(projected) || !stableOwnerValueOperand(ownedRead(projected)) {
				t.Fatal("temporary field snapshot or stable-field distinction lost")
			}
		}
	}
}

func TestStableFieldArgumentRoots(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	record := RecordType([]RecordField{{"first", owner}, {"second", owner}})
	r, s := ownedVar("r", record), ownedVar("s", record)
	fs := map[string]Function{"pair": {Symbol: "pair", Parameters: []Value{{Name: "a", Type: owner, Ownership: OwnershipBorrowMut}, {Name: "b", Type: owner, Ownership: OwnershipBorrow}, {Name: "n", Type: TypeI64}}, Result: TypeI64}, "step": {Symbol: "step", Result: TypeI64}}
	for _, same := range []bool{false, true} {
		other := s
		if same {
			other = r
		}
		e := ownedCall("pair", TypeI64, projectedField(r, "first", owner), projectedField(other, "second", owner), ownedCall("step", TypeI64))
		if !cppStableOwnerCallArguments(e, fs) {
			t.Fatal("staging shape lost stable field arguments")
		}
		flow := ownershipFlow{types: map[string]Type{"r": record, "s": record}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		err := validateOwnershipValue(e, &flow, fs)
		if (err != nil) != same || same && !strings.Contains(err.Error(), "incompatible within one expression") {
			t.Fatal("whole-record exclusive borrow unit changed", same, err)
		}
	}
}

func TestStableFieldSnapshotAliases(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	record := RecordType([]RecordField{{"owner", owner}})
	r, s := ownedVar("r", record), ownedVar("s", record)
	fs := map[string]Function{"take": {Symbol: "take", Parameters: []Value{{Name: "r", Type: record, Ownership: OwnershipConsume}, {Name: "n", Type: TypeI64}}, Result: TypeI64}}
	for _, same := range []bool{false, true} {
		other := s
		if same {
			other = r
		}
		e := ownedCall("take", TypeI64, r, ownedRead(projectedField(other, "owner", owner)))
		if !cppStableOwnerCallArguments(e, fs) {
			t.Fatal("independent field snapshot shape rejected")
		}
		flow := ownershipFlow{types: map[string]Type{"r": record, "s": record}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		err := validateOwnershipValue(e, &flow, fs)
		if (err != nil) != same || same && !strings.Contains(err.Error(), "incompatible within one expression") {
			t.Fatal("nested field observation bypassed consuming root exclusion", same, err)
		}
	}
}
