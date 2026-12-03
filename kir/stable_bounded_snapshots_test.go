package kir

import (
	"strings"
	"testing"
)

func TestStableBoundedSnapshots(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		token := BoundedBoxType(element)
		value := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			value.Value = "true"
		}
		ctor := Expression{Op: "bounded-new", Type: token, Arguments: []Expression{value}}
		checked := RecordType([]RecordField{{"ok", TypeBool}, {"value", element}})
		for _, receiver := range []Expression{ctor, ownedCall("fresh", token, value), selectValue(effectBool(true), ctor, ctor)} {
			read := Expression{Op: "bounded-read", Type: checked, Arguments: []Expression{receiver}}
			has := Expression{Op: "bounded-has", Type: TypeBool, Arguments: []Expression{receiver}}
			for _, snapshot := range []Expression{read, has} {
				if !stableOwnerValueOperand(snapshot) || !cppValueSequenceArgument(snapshot) {
					t.Fatal("checked bounded value lost staging", element, receiver.Op, snapshot.Op)
				}
				owner := OwnedScalarType(TypeI64)
				functions := map[string]Function{"use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipBorrow}, {Name: "value", Type: snapshot.Type}}, Result: TypeI64}, "fresh": {Symbol: "fresh", Parameters: []Value{{Name: "value", Type: element}}, Result: token}}
				e := ownedCall("use", TypeI64, ownedVar("p", owner), snapshot)
				code, err := emitCPPExpressionWithEffects(e, map[string]string{"p": "owner"}, functions, map[string]bool{"fresh": true})
				if err != nil || !strings.Contains(code, "auto& kir_operand0 = owner;") || !strings.Contains(code, "auto kir_ordered0 =") {
					t.Fatal("snapshot/owner staging lost", err, code)
				}
			}
		}
		if stableOwnerValueOperand(ctor) {
			t.Fatal("raw bounded owner became a copy-value argument")
		}
	}
}

func TestStableBoundedSnapshotBoundaries(t *testing.T) {
	token := BoundedBoxType(TypeI64)
	one := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	for _, bad := range []Expression{
		{Op: "bounded-new", Type: token, Arguments: []Expression{{Op: "task-join", Type: TypeI64, Arguments: []Expression{{Op: "task-nil", Type: TaskType(TypeI64)}}}}},
		{Op: "call", Type: token, Target: "generic", TypeArguments: []Type{ParameterType("T")}, Arguments: []Expression{one}},
		{Op: "intrinsic", Type: token, Intrinsic: CPPMoveIntrinsic, Arguments: []Expression{ownedVar("p", token)}},
	} {
		if stableOwnerValueOperand(Expression{Op: "bounded-has", Type: TypeBool, Arguments: []Expression{bad}}) {
			t.Fatal("unproved temporary factory/operand admitted", bad.Op)
		}
	}
	owner := ownedVar("p", token)
	chosen := selectValue(effectBool(true), owner, Expression{Op: "bounded-new", Type: token, Arguments: []Expression{one}})
	read := Expression{Op: "bounded-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}}), Arguments: []Expression{chosen}}
	functions := map[string]Function{"use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: token, Ownership: OwnershipBorrow}, {Name: "value", Type: read.Type}}, Result: TypeI64}}
	e := ownedCall("use", TypeI64, owner, read)
	if !cppStableOwnerCallArguments(e, functions) {
		t.Fatal("snapshot shape not admitted")
	}
	flow := ownershipFlow{types: map[string]Type{"p": token}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(e, &flow, functions); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
		t.Fatal("selected snapshot bypassed alias exclusion", err)
	}
}
