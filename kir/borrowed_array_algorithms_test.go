package kir

import (
	"bytes"
	"strings"
	"testing"
)

func borrowedArrayModule() Module {
	m := orderedOwnerModule(false)
	typ := m.Functions[0].Parameters[0].Type
	input := Expression{Op: "array-new", Type: ArrayType(3, TypeU32), Arguments: []Expression{effectConstant(1), effectConstant(2), effectConstant(3)}}
	e := Expression{Op: "borrowed-array-map", Type: input.Type, Target: "before", Arguments: []Expression{input, ownedVar("r", typ)}}
	index := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{ownedVar("values", e.Type), effectConstant(2)}}
	m.Functions[2].Body = append(m.Functions[2].Body[:1], ownedDeclare("values", e), ownedReturn(index))
	return m
}
func TestBorrowedArrayTransportAndEmission(t *testing.T) {
	m := borrowedArrayModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("noncanonical borrowed array", err)
	}
	cpp, err := EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"#include <functional>", "std::ref(", "&before", "kir_algo_callback(kir_algo_capture_0, "} {
		if !strings.Contains(string(cpp), want) {
			t.Fatal("missing direct borrowed array", want)
		}
	}
	if _, err := EmitExecutable(n, BackendCPP); err != nil {
		t.Fatal("executable symbol rewriting", err)
	}
	if _, err := EmitGo(n, "test"); err == nil {
		t.Fatal("owning callback crossed target ABI")
	}
}
func TestBorrowedArrayValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Module)
	}{
		{"missing target", func(m *Module) { m.Functions[2].Body[1].Value.Target = "missing" }},
		{"missing receiver", func(m *Module) { e := m.Functions[2].Body[1].Value; e.Arguments = e.Arguments[:1] }},
		{"snapshot metadata", func(m *Module) { m.Functions[2].Body[1].Value.SnapshotArguments = true }},
		{"unrelated metadata", func(m *Module) { m.Functions[2].Body[1].Value.Name = "extra" }},
		{"unknown specialization", func(m *Module) { m.Functions[2].Body[1].Value.TypeArguments = []Type{TypeU32} }},
		{"consuming receiver", func(m *Module) { m.Functions[len(m.Functions)-1].Parameters[0].NoConsume = false }},
		{"readonly receiver", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
		{"moved receiver", func(m *Module) {
			body := m.Functions[2].Body
			move := ownedDiscard(ownedCall("pass", body[0].Type, ownedVar("r", body[0].Type)))
			m.Functions[2].Body = append(body[:1], append([]Statement{move}, body[1:]...)...)
		}},
		{"unstable receiver", func(m *Module) { e := m.Functions[2].Body[1].Value; e.Arguments[1] = *m.Functions[2].Body[0].Value }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := borrowedArrayModule()
			tc.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid borrowed array accepted")
			}
		})
	}
}
func TestBorrowedArrayMutationInference(t *testing.T) {
	m := borrowedArrayModule()
	typ := m.Functions[0].Parameters[0].Type
	e := *m.Functions[2].Body[1].Value
	e.Arguments = append([]Expression(nil), e.Arguments...)
	e.Arguments[1] = ownedVar("receiver", typ)
	wrapper := Function{Name: "Wrapped", Symbol: "wrapped", Result: TypeU32, Parameters: []Value{{Name: "receiver", Type: typ, NoConsume: true}}, Body: []Statement{ownedDiscard(e), ownedReturn(effectConstant(0))}}
	m.Functions = append(m.Functions, wrapper)
	m = InferOwnership(m)
	if got := m.Functions[len(m.Functions)-1].Parameters[0].Ownership; got != OwnershipBorrowMut {
		t.Fatal("callback mutation hidden", got)
	}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
}
func TestBorrowedArrayEnclosingOwnership(t *testing.T) {
	m := InferOwnership(borrowedArrayModule())
	fs := functionMap(m)
	e := *m.Functions[2].Body[1].Value
	r := e.Arguments[1]
	fs["outer"] = Function{Symbol: "outer", Parameters: []Value{{Type: r.Type, Ownership: OwnershipBorrowMut}, {Type: e.Type, Ownership: OwnershipValue}}}
	outer := ownedCall("outer", TypeU32, r, e)
	flow := ownershipFlow{types: map[string]Type{"r": r.Type}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(outer, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("enclosing borrow lost", err)
	}
}

func TestBorrowedArrayReceiverAliases(t *testing.T) {
	for _, mutate := range []bool{false, true} {
		m := borrowedArrayModule()
		typ := m.Functions[0].Parameters[0].Type
		a, b := ownedVar("a", typ), ownedVar("b", typ)
		body := []Statement{ownedReturn(effectBinary("+", TypeU32, ownedCall("read", TypeU32, a), ownedCall("read", TypeU32, b)))}
		if mutate {
			body = append([]Statement{ownedDiscard(ownedCall("write", TypeVoid, a))}, body...)
		}
		m.Functions = append(m.Functions, Function{Name: "Pair", Symbol: "pair", Parameters: []Value{{Name: "a", Type: typ, NoConsume: true}, {Name: "b", Type: typ, NoConsume: true}, {Name: "n", Type: TypeU32}}, Result: TypeU32, Body: body})
		e := m.Functions[2].Body[1].Value
		e.Target = "pair"
		e.Arguments = append(e.Arguments, e.Arguments[1])
		err := Validate(m)
		if mutate && (err == nil || !strings.Contains(err.Error(), "incompatible")) {
			t.Fatal("mutable receiver alias accepted", err)
		}
		if !mutate && err != nil {
			t.Fatal("compatible readonly receivers rejected", err)
		}
	}
}
