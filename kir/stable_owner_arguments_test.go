package kir

import (
	"strings"
	"testing"
)

func TestStableOwnerArgumentReferences(t *testing.T) {
	for _, typ := range []Type{OwnedScalarType(TypeI64), RecordType([]RecordField{{Name: "owner", Type: OwnedScalarType(TypeI64)}}), NativeObjectType("native.hpp", "Object"), BoundedBoxType(TypeI64)} {
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			functions := map[string]Function{
				"use":  {Symbol: "use", Parameters: []Value{{Name: "p", Type: typ, Ownership: mode}, {Name: "n", Type: TypeI64, Ownership: OwnershipValue}}, Result: TypeI64},
				"step": {Symbol: "step", Result: TypeI64},
			}
			effects := map[string]bool{"step": true}
			e := ownedCall("use", TypeI64, ownedVar("p", typ), ownedCall("step", TypeI64))
			if !needsCPPStableOwnerCallArguments(e, functions, effects) {
				t.Fatal("stable owner rejected", typ, mode)
			}
			code, err := emitCPPExpressionWithEffects(e, map[string]string{"p": "owner"}, functions, effects)
			if err != nil || !strings.Contains(code, "auto& kir_operand0 = owner;") {
				t.Fatal("owner copied during staging", typ, mode, err, code)
			}
			if !strings.Contains(code, "auto kir_ordered0 = step();") {
				t.Fatal("call order not staged", code)
			}
			moved := strings.Contains(code, "std::move(kir_operand0)")
			if moved != (mode == OwnershipConsume) {
				t.Fatal("borrow/consume mode lost", code)
			}
		}
	}
}
func TestStableOwnerArgumentBoundaries(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	one := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	functions := map[string]Function{"use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipConsume}, {Name: "n", Type: TypeI64}}, Result: TypeI64}, "step": {Symbol: "step", Result: TypeI64}, "snapshot": {Symbol: "snapshot", Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipBorrow}}, Result: TypeI64}}
	e := ownedCall("use", TypeI64, p, ownedCall("step", TypeI64))
	effects := map[string]bool{"step": true}
	if !needsCPPStableOwnerCallArguments(e, functions, effects) {
		t.Fatal("baseline stable call rejected")
	}
	for _, edit := range []func(*Expression, map[string]Function){
		func(e *Expression, _ map[string]Function) { e.Op = "indirect-call" },
		func(e *Expression, _ map[string]Function) { e.TypeArguments = []Type{TypeI64} },
		func(e *Expression, f map[string]Function) {
			callee := f["use"]
			callee.TypeParameters = []TypeParameter{{Name: "T", Constraint: "integer"}}
			f["use"] = callee
		},
	} {
		copy := e
		copy.Arguments = append([]Expression(nil), e.Arguments...)
		fs := map[string]Function{}
		for name, f := range functions {
			fs[name] = f
		}
		edit(&copy, fs)
		if cppStableOwnerCallArguments(copy, fs) {
			t.Fatal("unsupported lifetime/generic/indirect shape opened")
		}
	}
	// Ordinary flow retains whole-expression alias checks despite staged calls.
	conflict := ownedCall("use", TypeI64, p, ownedCall("snapshot", TypeI64, p))
	flow := ownershipFlow{types: map[string]Type{"p": owner}, modes: map[string]OwnershipMode{"p": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(conflict, &flow, functions); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
		t.Fatal("staging bypassed alias protection", err)
	}
	if !cppValueSequenceArgument(ownedRead(p)) || !cppValueSequenceArgument(ownedRead(ownedNew(one))) {
		t.Fatal("independent scalar snapshot rejected")
	}
	for _, value := range []Expression{{Op: "shared-new", Type: SharedBoxType(TypeI64), Arguments: []Expression{one}}, {Op: "task-nil", Type: TaskType(TypeI64)}, {Op: "bounded-new", Type: BoundedBoxType(TypeI64), Arguments: []Expression{one}}} {
		if stableOwnerValueOperand(value) {
			t.Fatal("new mixed profile opened temporary/shared/task lifetimes")
		}
	}
}
