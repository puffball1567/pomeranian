package kir

import (
	"strings"
	"testing"
)

func TestOwnerSnapshotFactories(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	token := BoundedBoxType(TypeI64)
	box := OwnedScalarType(TypeI64)
	record := RecordType([]RecordField{{"owner", box}, {"tag", TypeI64}})
	for _, resource := range []Expression{ownedVar("p", token), ownedVar("p", box), ownedVar("p", record), projectedField(ownedVar("p", record), "owner", box)} {
		for _, generic := range []bool{false, true} {
			call := ownedCall("make", token, resource, one)
			if generic {
				call.TypeArguments = []Type{TypeI64}
			}
			read := Expression{Op: "bounded-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}}), Arguments: []Expression{call}}
			if !stableOwnerValueOperand(read) || !cppValueSequenceArgument(read) {
				t.Fatal("stable factory resource rejected", resource.Type, resource.Op, generic)
			}
		}
	}
	for _, argument := range []Type{TypeBool, TypeI64, TypeF32, TypeF64, TypeC64, TypeC128, TypeString, ArrayType(2, TypeI64), DynamicArrayType(TypeI64), MapType(TypeString, TypeI64), RecordType([]RecordField{{"v", TypeI64}}), FunctionType([]Type{TypeI64}, TypeI64)} {
		call := ownedCall("make", token, ownedVar("value", argument))
		call.TypeArguments = []Type{argument}
		if !stableBoundedSnapshotOwner(call) {
			t.Fatal("closed copy-value factory rejected", argument)
		}
	}
	for _, argument := range []Expression{ownedVar("ref", ScalarRefType(TypeI64)), ownedVar("shared", SharedBoxType(TypeI64)), ownedVar("channel", ChannelType(TypeI64)), ownedVar("task", TaskType(TypeI64))} {
		if stableBoundedSnapshotOwner(ownedCall("bad", token, argument)) {
			t.Fatal("new temporary/native/reference/communication lifetime admitted", argument.Type, argument.Op)
		}
	}
	for _, typ := range []Type{ParameterType("T"), token, box, ScalarRefType(TypeI64), ArrayType(0, ParameterType("T"))} {
		call := ownedCall("bad", token, one)
		call.TypeArguments = []Type{typ}
		if stableBoundedSnapshotOwner(call) {
			t.Fatal("symbolic/resource specialization admitted", typ)
		}
	}
}

func TestOwnerSnapshotFactoryAliases(t *testing.T) {
	token := BoundedBoxType(TypeI64)
	p := ownedVar("p", token)
	call := ownedCall("pass", token, p)
	read := Expression{Op: "bounded-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}}), Arguments: []Expression{call}}
	fs := map[string]Function{"pass": {Symbol: "pass", Parameters: []Value{{Name: "p", Type: token, Ownership: OwnershipConsume}}, Result: token}, "use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: token, Ownership: OwnershipBorrow}, {Name: "value", Type: read.Type}}, Result: TypeI64}}
	e := ownedCall("use", TypeI64, p, read)
	if !cppStableOwnerCallArguments(e, fs) {
		t.Fatal("factory snapshot shape rejected")
	}
	flow := ownershipFlow{types: map[string]Type{"p": token}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(e, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
		t.Fatal("factory consume bypassed sibling alias check", err)
	}
}
