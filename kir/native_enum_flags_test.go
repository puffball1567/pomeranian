package kir

import (
	"bytes"
	"testing"
)

func TestNativeEnumFlagContracts(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		for _, op := range []string{"enum-or", "enum-and", "enum-xor", "enum-not", "enum-without", "enum-has-all", "enum-has-any"} {
			m := nativeEnumModule(base)
			f := &m.Functions[0]
			typ := f.Parameters[0].Type
			e := Expression{Op: op, Type: typ, Arguments: []Expression{ownedVar("mode", typ)}}
			if op != "enum-not" {
				f.Parameters = append(f.Parameters, Value{Name: "mask", Type: typ})
				e.Arguments = append(e.Arguments, ownedVar("mask", typ))
			}
			if nativeEnumFlagPredicate(op) {
				e.Type = TypeBool
			}
			f.Result = e.Type
			f.Body = []Statement{ownedReturn(e)}
			m.Functions[1].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, base, err)
			}
			n, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(n)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("enum flag transport", err)
			}
			if _, err = EmitCPP(n); err != nil {
				t.Fatal(err)
			}
			for _, edit := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeI64 }, func(e *Expression) { e.Target = "metadata" }, func(e *Expression) { e.Value = "metadata" }, func(e *Expression) { e.Intrinsic = "metadata" }, func(e *Expression) { e.Operator = "|" }, func(e *Expression) { e.Fields = []string{"x"} }, func(e *Expression) { e.TypeArguments = []Type{typ} }, func(e *Expression) { e.Arguments[0].Type = base }, func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) }} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&bad)
				if validateNativeEnumFlags(bad) == nil {
					t.Fatal("invalid enum flags accepted", op)
				}
			}
			if len(e.Arguments) == 2 {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				bad.Arguments[1].Type = NativeEnumType("enums.hpp", "native::Other", base)
				if validateNativeEnumFlags(bad) == nil {
					t.Fatal("nominal identity lost")
				}
			}
		}
	}
}
func TestNativeEnumFlagStaging(t *testing.T) {
	typ := NativeEnumType("enums.hpp", "native::Mode", TypeU8)
	box := OwnedScalarType(TypeI64)
	c := ownedVar("c", box)
	fs := map[string]Function{"left": {Symbol: "left", Result: typ, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}}, "right": {Symbol: "right", Result: typ, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}}, "outer": {Symbol: "outer", Result: TypeBool, Parameters: []Value{{Name: "flag", Type: typ}, {Name: "value", Type: TypeI64}}}}
	e := Expression{Op: "enum-or", Type: typ, Arguments: []Expression{ownedCall("left", typ, c), ownedCall("right", typ, c)}}
	f := callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err != nil {
		t.Fatal("completed operand borrows", err)
	}
	f = callbackStageFlow()
	if err := validateOwnershipValue(ownedCall("outer", TypeBool, e, ownedRead(c)), &f, fs); err == nil {
		t.Fatal("outer alias weakened")
	}
	first := fs["left"]
	first.Parameters[0].Ownership = OwnershipConsume
	fs["left"] = first
	f = callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err == nil {
		t.Fatal("consumed left operand reused on right")
	}
	if needsCPPSequencing(e, map[string]bool{"left": true, "right": true}) {
		t.Fatal("enum flags already stage their operands")
	}
}
