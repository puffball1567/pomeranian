package kir

import (
	"fmt"
	"testing"
)

func ownedArraySpliceModule(inserted int, omitted bool) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	f.Parameters = f.Parameters[:1]
	args := []Expression{ownedVar("xs", f.Parameters[0].Type)}
	positions := []string{"start"}
	if !omitted {
		positions = append(positions, "count")
	}
	for _, name := range positions {
		f.Parameters = append(f.Parameters, Value{Name: name, Type: TypeI64})
		args = append(args, ownedVar(name, TypeI64))
	}
	for i := 0; i < inserted; i++ {
		name := fmt.Sprintf("p%d", i)
		typ := OwnedScalarType(TypeI64)
		f.Parameters = append(f.Parameters, Value{Name: name, Type: typ})
		args = append(args, ownedVar(name, typ))
	}
	f.Result = ownedArraySpliceResult(f.Parameters[0].Type)
	f.Body = []Statement{ownedReturn(Expression{Op: "dynamic-box-splice", Type: f.Result, Arguments: args})}
	return m
}
func TestOwnedArraySpliceContracts(t *testing.T) {
	for _, variant := range []struct {
		n       int
		omitted bool
	}{{0, true}, {0, false}, {1, false}, {2, false}, {4, false}} {
		m := ownedArraySpliceModule(variant.n, variant.omitted)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		pick := m.Functions[3]
		pick.Name, pick.Symbol = "Pick", "pick_splice"
		pick.Result = pick.Parameters[0].Type
		field := Expression{Op: "record-field", Type: pick.Result, Name: "removed", Arguments: []Expression{*pick.Body[0].Value}}
		if !temporaryOwnerFieldArgument(field) {
			t.Fatal("detached result field must transfer from its temporary")
		}
		pick.Body = []Statement{ownedReturn(field)}
		projected := m
		projected.Functions = append(append([]Function(nil), m.Functions...), pick)
		if _, err := EmitCPP(projected); err != nil {
			t.Fatal("temporary removed-owner projection", err)
		}
		f := InferOwnership(m).Functions[3]
		if f.Parameters[0].Ownership != OwnershipBorrowMut {
			t.Fatal("receiver must remain mutable borrowed")
		}
		for i, p := range f.Parameters {
			if i >= 3 && p.Ownership != OwnershipConsume {
				t.Fatal("inserted owner must transfer", p)
			}
		}
		for _, edit := range []func(*Expression){func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Type = e.Arguments[0].Type }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Name = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) }, func(e *Expression) { e.Arguments[1].Type = TypeU64 }, func(e *Expression) {
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeString, Value: "bad"})
		}} {
			e := *f.Body[0].Value
			e.Arguments = append([]Expression(nil), e.Arguments...)
			edit(&e)
			if err := validateOwnedArrayAccess(e); err == nil {

				t.Fatal("malformed splice accepted", variant, e)
			}
		}
	}
}
func TestOwnedArraySpliceOwnership(t *testing.T) {
	array := DynamicArrayType(OwnedScalarType(TypeI64))
	box := OwnedScalarType(TypeI64)
	xs := ownedVar("xs", array)
	c := ownedVar("c", box)
	p := ownedVar("p", box)
	fs := callbackStageFunctions()
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: array, Ownership: OwnershipBorrow}}}
	fs["newbox"] = Function{Symbol: "newbox", Result: box, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}}
	e := Expression{Op: "dynamic-box-splice", Type: ownedArraySpliceResult(array), Arguments: []Expression{xs, ownedCall("peek", TypeI64, xs), {Op: "constant", Type: TypeI64, Value: "0"}, p}}
	fresh := func() ownershipFlow { f := callbackStageFlow(); f.types["p"] = box; return f }
	flow := fresh()
	if err := validateOwnershipValue(e, &flow, fs); err != nil {
		t.Fatal("snapshot and transfer", err)
	}
	if !flow.moved["p"] || flow.moved["xs"] {
		t.Fatal("only inserted owner transfers")
	}
	for _, edit := range []func(*ownershipFlow){func(f *ownershipFlow) { f.readOnly["xs"] = true }, func(f *ownershipFlow) { f.references["saved"] = referenceOrigins{"xs"} }, func(f *ownershipFlow) { f.moved["xs"] = true }, func(f *ownershipFlow) { f.modes["p"] = OwnershipBorrow }, func(f *ownershipFlow) { f.references["saved"] = referenceOrigins{"p"} }} {
		flow = fresh()
		edit(&flow)
		if err := validateOwnershipValue(e, &flow, fs); err == nil {
			t.Fatal("invalid ownership accepted")
		}
	}
	bad := e
	bad.Arguments = append(append([]Expression(nil), e.Arguments...), p)
	flow = fresh()
	if err := validateOwnershipValue(bad, &flow, fs); err == nil {
		t.Fatal("duplicate inserted owner accepted")
	}
	bad.Arguments = append([]Expression(nil), e.Arguments...)
	bad.Arguments[1] = ownedCall("edit", TypeI64, xs)
	flow = fresh()
	if err := validateOwnershipValue(bad, &flow, fs); err == nil {
		t.Fatal("held input mutated")
	}
	e.Arguments = []Expression{ownedCall("make", array, c), ownedCall("context", TypeI64, c), ownedCall("context", TypeI64, c), ownedCall("newbox", box, c), ownedCall("newbox", box, c)}
	flow = fresh()
	if err := validateOwnershipValue(e, &flow, fs); err != nil {
		t.Fatal("separate factory stages", err)
	}
}
