package kir

import (
	"bytes"
	"testing"
)

func TestOwnedArrayCloneContracts(t *testing.T) {
	for _, payload := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64, TypeBool, TypeF32, TypeF64, TypeString} {
		a := DynamicArrayType(OwnedScalarType(payload))
		for _, op := range []string{"dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-to-values"} {
			args := []Expression{ownedVar("xs", a)}
			result := a
			if op == "dynamic-box-to-values" {
				result = DynamicArrayType(payload)
			}
			if op == "dynamic-box-clone-range" {
				args = append(args, Expression{Op: "constant", Type: TypeI64, Value: "-1"})
			}
			e := Expression{Op: op, Type: result, Arguments: args}
			m := Module{Version: Version, Name: "clones", Entry: "entry", Memory: MemoryHosted, Functions: []Function{{Name: "Clone", Symbol: "clone", Result: result, Parameters: []Value{{Name: "xs", Type: a}}, Body: []Statement{ownedReturn(e)}}}}
			m.Functions = append(m.Functions, Function{Name: "result", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}})
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(payload, op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("transport", err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			if InferOwnership(m).Functions[0].Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("must borrow", op)
			}
			for _, edit := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Value = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{payload} }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(payload) }, func(e *Expression) {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeU64, Value: "0"})
			}} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&bad)
				if validateOwnedArrayAccess(bad) == nil {
					t.Fatal("invalid clone accepted", op)
				}
			}
		}
	}
}
func TestOwnedArrayCloneStaging(t *testing.T) {
	a := DynamicArrayType(OwnedScalarType(TypeI64))
	xs := ownedVar("xs", a)
	fs := callbackStageFunctions()
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: a, Ownership: OwnershipBorrow}}}
	e := Expression{Op: "dynamic-box-clone-range", Type: a, Arguments: []Expression{xs, ownedCall("peek", TypeI64, xs)}}
	f := callbackStageFlow()
	f.readOnly["xs"] = true
	if err := validateOwnershipValue(e, &f, fs); err != nil {
		t.Fatal("readonly source", err)
	}
	e.Arguments[1] = ownedCall("edit", TypeI64, xs)
	f = callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err == nil {
		t.Fatal("held receiver mutation accepted")
	}
}

func TestOwnedArrayCloneFactoryStaging(t *testing.T) {
	a := DynamicArrayType(OwnedScalarType(TypeI64))
	c := ownedVar("c", OwnedScalarType(TypeI64))
	fs := callbackStageFunctions()
	e := Expression{Op: "dynamic-box-clone-range", Type: a, Arguments: []Expression{ownedCall("make", a, c), ownedCall("context", TypeI64, c)}}
	f := callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err != nil {
		t.Fatal("completed factory borrow", err)
	}
	factory := fs["make"]
	factory.Parameters[0].Ownership = OwnershipConsume
	fs["make"] = factory
	f = callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err == nil {
		t.Fatal("factory consumption must precede endpoint read")
	}
	fs = callbackStageFunctions()
	f = callbackStageFlow()
	outer := ownedCall("outer", TypeI64, Expression{Op: "dynamic-box-to-values", Type: DynamicArrayType(TypeI64), Arguments: []Expression{ownedCall("make", a, c)}}, ownedRead(c))
	if err := validateOwnershipValue(outer, &f, fs); err == nil {
		t.Fatal("outer sibling alias weakened")
	}
}
