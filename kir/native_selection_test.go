package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeSelectionTransportAndInference(t *testing.T) {
	m := nativeObjectModule()
	typ := m.Functions[0].Result
	m.Functions[0].Parameters = []Value{{Name: "n", Type: TypeI64}}
	choose := Function{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "flag", Type: TypeBool}, {Name: "a", Type: typ}, {Name: "b", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(selectValue(ownedVar("flag", TypeBool), ownedVar("a", typ), ownedVar("b", typ)))}}
	m.Functions = append(m.Functions, choose)
	m.Functions[4].Body = []Statement{ownedDeclare("a", ownedCall("create", typ, Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedDeclare("b", ownedCall("create", typ, Expression{Op: "constant", Type: TypeI64, Value: "2"})), ownedDeclare("c", ownedCall("choose", typ, effectBool(true), ownedVar("a", typ), ownedVar("b", typ))), ownedReturn(ownedCall("read", TypeI64, ownedVar("c", typ)))}
	inferred := InferOwnership(m).Functions[len(m.Functions)-1]
	for _, p := range inferred.Parameters[1:] {
		if p.Ownership != OwnershipConsume {
			t.Fatal("selected native input did not infer consume", p)
		}
	}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("native selection transport", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "std::move(") || !strings.Contains(string(cpp), "else { return") {
		t.Fatal("native transfer/branch emission missing")
	}
	if _, err := EmitGo(decoded, "native"); err == nil {
		t.Fatal("native selection escaped C++ target restriction")
	}
}

func TestNativeSelectionCallBoundaries(t *testing.T) {
	typ := NativeObjectType("native.hpp", "Native")
	p := ownedVar("p", typ)
	for _, a := range []Expression{ownedCall("make", typ), selectValue(effectBool(true), p, p)} {
		for _, result := range []Type{typ, OwnedScalarType(TypeI64), BoundedBoxType(TypeI64)} {
			if !ownerSelectionBranch(ownedCall("pass", result, a)) {
				t.Fatal("native temporary/selected factory input rejected", result, a.Op)
			}
		}
		if !conditionalOwnerArgument(ownedCall("read", TypeI64, a), 0, a) {
			t.Fatal("native temporary/selected lazy argument rejected")
		}
	}
	f := Function{Name: "ChooseBorrowed", Symbol: "choose", Parameters: []Value{{Name: "p", Type: typ, Ownership: OwnershipBorrow}}, Result: typ, Body: []Statement{ownedReturn(selectValue(effectBool(true), p, p))}}
	m := nativeObjectModule()
	m.Functions = append(m.Functions, f)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "borrowed") {
		t.Fatal("borrowed native selection transferred", err)
	}
}
