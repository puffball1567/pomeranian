package kir

import (
	"strings"
	"testing"
)

func TestSelectDynamicArrayRoundtrip(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString, ParameterType("T")} {
		typ := DynamicArrayType(element)
		choice := selectValue(ownedVar("flag", TypeBool), ownedVar("left", typ), ownedVar("right", typ))
		f := Function{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "flag", Type: TypeBool}, {Name: "left", Type: typ}, {Name: "right", Type: typ}}, Result: typ, Body: []Statement{voidDiscard(choice), ownedReturn(choice)}}
		if element == ParameterType("T") {
			f.TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
		}
		m := Module{Version: Version, Name: "dynamic_choice", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(element, err)
		}
		m, err = Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = EmitCPP(m); err != nil {
			t.Fatal(element, err)
		}
		if _, err = EmitGo(m, "choice"); err == nil {
			t.Fatal("dynamic values exposed through retained Go backend")
		}
		code := emitSelect(choice, []string{"condition()", "left()", "right()"}, true)
		for _, call := range []string{"condition()", "left()", "right()"} {
			if strings.Count(code, call) != 1 {
				t.Fatal("conditional duplicated operand", code)
			}
		}
		if !strings.HasPrefix(code, "static_cast<"+cppType(typ)+">") || !strings.Contains(code, " ? ") {
			t.Fatal("lost independent value or native lazy branch", code)
		}
		m.Memory = ""
		if Validate(m) == nil {
			t.Fatal("dynamic conditional escaped hosted profile")
		}
	}
}

func TestSelectDynamicArrayRejections(t *testing.T) {
	typ := DynamicArrayType(TypeI64)
	base := selectValue(effectBool(true), ownedVar("left", typ), ownedVar("right", typ))
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments[0].Type = TypeI64 },
		func(e *Expression) { e.Arguments[1].Type = DynamicArrayType(TypeU64) },
		func(e *Expression) { e.Arguments[2].Type = ArrayType(1, TypeI64) },
		func(e *Expression) { e.Type = DynamicArrayType(TypeString) },
		func(e *Expression) { e.Arguments = e.Arguments[:2] },
		func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
	} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		mutate(&e)
		if validateSelect(e) == nil {
			t.Fatal("invalid or owner-bearing conditional accepted", e)
		}
	}
	for _, positive := range []Expression{
		selectValue(effectBool(true), ownedCall("input", typ, ownedNew(effectConstant(1))), ownedVar("right", typ)),
		selectValue(effectBinary("==", TypeBool, ownedRead(ownedNew(effectConstant(1))), effectConstant(1)), ownedVar("left", typ), ownedVar("right", typ)),
	} {
		if err := validateSelect(positive); err != nil {
			t.Fatal("copyable collection with temporary owner operand rejected", err)
		}
	}
	for _, element := range []Type{DynamicArrayType(OwnedScalarType(TypeI64)), ArrayType(1, OwnedScalarType(TypeI64))} {
		invalid := DynamicArrayType(element)
		if validateSelect(selectValue(effectBool(true), ownedVar("a", invalid), ownedVar("b", invalid))) == nil {
			t.Fatal("unsupported dynamic element escaped validation", element)
		}
	}
	owned := DynamicArrayType(OwnedScalarType(TypeI64))
	if err := validateSelect(selectValue(effectBool(true), ownedVar("a", owned), ownedVar("b", owned))); err != nil {
		t.Fatal("supported owning Box-array selection", err)
	}
	for _, element := range []Type{DynamicArrayType(TypeI64), ArrayType(1, DynamicArrayType(TypeI64))} {
		nested := DynamicArrayType(element)
		if err := validateSelect(selectValue(effectBool(true), ownedVar("a", nested), ownedVar("b", nested))); err != nil {
			t.Fatal("copyable nested dynamic value rejected", err)
		}
	}
}
