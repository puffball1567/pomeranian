package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestMixedConcatValidation(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString, ArrayType(2, TypeString), DynamicArrayType(TypeString), RecordType([]RecordField{{"data", DynamicArrayType(TypeString)}}), FunctionType([]Type{TypeI64}, TypeI64)} {
		for _, n := range []uint64{0, 1, 4096} {
			fixed := Expression{Type: ArrayType(n, element)}
			dynamic := Expression{Type: DynamicArrayType(element)}
			for _, args := range [][]Expression{{fixed, dynamic}, {dynamic, fixed}, {fixed, dynamic, fixed}, {fixed, fixed}} {
				e := Expression{Op: "dynamic-concat", Type: dynamic.Type, Arguments: args}
				if err := validateDynamicArray(e); err != nil {
					t.Fatal(element, n, err)
				}
				for _, change := range []func(*Expression){
					func(e *Expression) { e.Type = ArrayType(n, element) },
					func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, element) },
					func(e *Expression) { e.Arguments[0].Type = TypeI64 },
					func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeVoid) },
					func(e *Expression) { e.Name = "extra" },
					func(e *Expression) { e.TypeArguments = []Type{element} },
				} {
					bad := e
					bad.Arguments = append([]Expression(nil), e.Arguments...)
					change(&bad)
					if validateDynamicArray(bad) == nil {
						t.Fatal("invalid concat", element, n, bad)
					}
				}
			}
		}
	}
	for _, element := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64), MapType(TypeString, OwnedScalarType(TypeI64)), RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})} {
		e := Expression{Op: "dynamic-concat", Type: DynamicArrayType(element), Arguments: []Expression{{Type: ArrayType(0, element)}, {Type: ArrayType(0, element)}}}
		if validateDynamicArray(e) == nil {
			t.Fatal("empty storage hid resource", element)
		}
	}
}

func TestMixedConcatTransport(t *testing.T) {
	element := ParameterType("T")
	fixed, dynamic := ArrayType(2, element), DynamicArrayType(element)
	value := Expression{Op: "dynamic-concat", Type: dynamic, Arguments: []Expression{ownedVar("fixed", fixed), ownedVar("dynamic", dynamic), ownedVar("fixed", fixed)}}
	m := genericFunctionValueModule()
	m.Memory = MemoryHosted
	m.Functions = append(m.Functions, Function{Name: "Join", Symbol: "join_values", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}, Parameters: []Value{{Name: "fixed", Type: fixed}, {Name: "dynamic", Type: dynamic}}, Result: dynamic, Body: []Statement{ownedReturn(value)}})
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
		t.Fatal("transport", err)
	}
	code, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(code), "join_values") {
		t.Fatal("emission", err)
	}
	m.Functions[len(m.Functions)-1].TypeParameters[0].Constraint = "any"
	if Validate(m) == nil {
		t.Fatal("unbounded mixed conversion accepted")
	}
}

func TestMixedConcatCopyPolicy(t *testing.T) {
	p := ParameterType("T")
	for _, bound := range []string{"any", "comparable", "ordered", "number", "integer", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}}
		dynamic := Expression{Type: DynamicArrayType(p)}
		owning := Expression{Op: "dynamic-concat", Type: dynamic.Type, Arguments: []Expression{dynamic, dynamic}}
		if err := validateDynamicConcatForFunction(f, owning); err != nil {
			t.Fatal("owning-only policy changed", bound, err)
		}
		for _, element := range []Type{p, ArrayType(0, p), DynamicArrayType(p), RecordType([]RecordField{{"v", p}}), FunctionType([]Type{p}, p)} {
			e := Expression{Op: "dynamic-concat", Type: DynamicArrayType(element), Arguments: []Expression{{Type: ArrayType(0, element)}, {Type: DynamicArrayType(element)}}}
			if err := validateDynamicConcatForFunction(f, e); (err == nil) != (bound != "any") {
				t.Fatal("fixed-to-owning universal copy proof", bound, element, err)
			}
		}
	}
}
