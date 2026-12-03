package kir

import (
	"strings"
	"testing"
)

func callbackStageFlow() ownershipFlow {
	return ownershipFlow{types: map[string]Type{"c": OwnedScalarType(TypeI64), "xs": DynamicArrayType(OwnedScalarType(TypeI64))}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
}

func callbackStageFunctions() map[string]Function {
	box := OwnedScalarType(TypeI64)
	array := DynamicArrayType(box)
	return map[string]Function{
		"make":    {Symbol: "make", Result: array, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}},
		"context": {Symbol: "context", Result: TypeI64, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}},
		"consume": {Symbol: "consume", Result: TypeI64, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipConsume}}},
		"edit":    {Symbol: "edit", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: array, Ownership: OwnershipBorrowMut}}},
		"outer":   {Symbol: "outer", Result: TypeI64, Parameters: []Value{{Name: "values", Type: DynamicArrayType(TypeI64)}, {Name: "v", Type: TypeI64}}},
	}
}

func callbackStageMap() Expression {
	box := OwnedScalarType(TypeI64)
	array := DynamicArrayType(box)
	c := ownedVar("c", box)
	return Expression{Op: "dynamic-box-map", Type: DynamicArrayType(TypeI64), Arguments: []Expression{ownedCall("make", array, c), {Op: "function-ref", Target: "callback", Type: FunctionType([]Type{TypeI64, TypeI64}, TypeI64)}, ownedCall("context", TypeI64, c)}}
}

func TestOwnedArrayCallbackOperandStaging(t *testing.T) {
	e := callbackStageMap()
	if err := validateOwnedArrayAccess(e); err != nil {
		t.Fatal(err)
	}
	fs := callbackStageFunctions()
	flow := callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err != nil {
		t.Fatal("independent temporary stages must end their borrows", err)
	}
	if flow.moved["c"] || flow.moved["xs"] {
		t.Fatal("borrow moved a source owner")
	}
	// Stable input storage remains read-only throughout callback preparation.
	held := e
	held.Arguments = append([]Expression(nil), e.Arguments...)
	held.Arguments[0] = ownedVar("xs", DynamicArrayType(OwnedScalarType(TypeI64)))
	held.Arguments[2] = ownedCall("edit", TypeI64, held.Arguments[0])
	flow = callbackStageFlow()
	if err := validateOwnershipValue(held, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("held input alias escaped checking", err)
	}
	// Transfers still affect the following stage's ordinary moved-state walk.
	fs = callbackStageFunctions()
	f := fs["make"]
	f.Parameters[0].Ownership = OwnershipConsume
	fs["make"] = f
	flow = callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err == nil {
		t.Fatal("consumed factory argument reused by callback preparation")
	}
	// Enclosing unstaged calls retain the strongest use, including nested writes.
	fs = callbackStageFunctions()
	flow = callbackStageFlow()
	outside := ownedCall("outer", TypeI64, e, ownedRead(ownedVar("c", OwnedScalarType(TypeI64))))
	if err := validateOwnershipValue(outside, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("outer sibling alias was weakened", err)
	}
}

func TestOwnedArrayFoldCaptureBeforeSeedOwnership(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	c := ownedVar("c", box)
	e := Expression{Op: "dynamic-box-reduce", Type: TypeI64, Arguments: []Expression{ownedVar("xs", DynamicArrayType(box)), {Op: "function-ref", Target: "callback", Type: FunctionType([]Type{TypeI64, TypeI64, TypeI64}, TypeI64)}, ownedRead(c), ownedCall("consume", TypeI64, c)}}
	if err := validateOwnedArrayAccess(e); err != nil {
		t.Fatal(err)
	}
	flow := callbackStageFlow()
	fs := callbackStageFunctions()
	if err := validateOwnershipValue(e, &flow, fs); err == nil {
		t.Fatal("seed read an owner consumed while preparing captures")
	}
	// Reading a captured independent scalar before an eager consuming seed is valid.
	e.Arguments[2], e.Arguments[3] = e.Arguments[3], e.Arguments[2]
	flow = callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err != nil {
		t.Fatal("capture snapshot did not finish before the seed", err)
	}
	if !flow.moved["c"] || flow.moved["xs"] {
		t.Fatal("wrong staged transfer state", flow.moved)
	}
}
