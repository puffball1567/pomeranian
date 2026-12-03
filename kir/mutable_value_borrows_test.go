package kir

import (
	"strings"
	"testing"
)

func TestMutableValueBorrowGuards(t *testing.T) {
	x := ownedVar("x", TypeU32)
	fs := map[string]Function{"step": {Symbol: "step", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Parameters: []Value{{Name: "v", Type: ParameterType("T"), Ownership: OwnershipBorrowMut}}, Result: TypeU32}}
	step := ownedCall("step", TypeU32, x)
	step.TypeArguments = []Type{TypeU32}
	flow := func() ownershipFlow {
		return ownershipFlow{types: map[string]Type{"x": TypeU32}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	}
	f := flow()
	if err := validateOwnershipValue(step, &f, fs); err != nil {
		t.Fatal("stable value reference", err)
	}
	f = flow()
	f.readOnly["x"] = true
	if err := validateOwnershipValue(step, &f, fs); err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Fatal("readonly scalar became mutable", err)
	}
	f = flow()
	f.modes["x"] = OwnershipBorrow
	if err := validateOwnershipValue(step, &f, fs); err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Fatal("borrowed scalar became mutable", err)
	}
	for _, e := range []Expression{effectBinary("+", TypeU32, step, x), effectBinary("+", TypeU32, x, step), effectBinary("+", TypeU32, step, step)} {
		f = flow()
		if err := validateOwnershipValue(e, &f, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
			t.Fatal("unsequenced mutable value alias", err)
		}
	}

	for _, typ := range []Type{ScalarRefType(TypeU32), RecordType([]RecordField{{Name: "view", Type: ScalarRefType(TypeU32)}}), ParameterType("Unknown")} {
		value := step
		value.Arguments = []Expression{ownedVar("x", typ)}
		value.TypeArguments = []Type{typ}
		f = flow()
		f.types["x"] = typ
		if err := validateOwnershipExpression(value, &f, fs); err == nil || !strings.Contains(err.Error(), "independent value storage") {
			t.Fatal("unproven reference/value storage accepted", typ, err)
		}
	}
	if !expressionMutatesName(step, "x", fs) {
		t.Fatal("mutable value call effect lost")
	}
}
