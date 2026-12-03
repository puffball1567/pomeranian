package kir

import (
	"bytes"
	"strings"
	"testing"
)

func genericFunctionValueModule() Module {
	parameter := ParameterType("T")
	ref := Expression{Op: "function-ref", Target: "identity", Type: FunctionType([]Type{TypeI64}, TypeI64), TypeArguments: []Type{TypeI64}}
	return Module{Version: Version, Name: "generic_values", Entry: "result", Functions: []Function{
		{Name: "Identity", Symbol: "identity", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Parameters: []Value{{Name: "x", Type: parameter}}, Result: parameter, Body: []Statement{ownedReturn(ownedVar("x", parameter))}},
		{Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("f", ref), ownedReturn(callableInvoke(ownedVar("f", ref.Type), Expression{Op: "constant", Type: TypeI64, Value: "42"}))}},
	}}
}

func TestGenericFunctionValueValidation(t *testing.T) {
	m := genericFunctionValueModule()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	for i, mutate := range []func(*Module){
		func(m *Module) { m.Functions[1].Body[0].Value.TypeArguments = nil },
		func(m *Module) {
			m.Functions[1].Body[0].Value.TypeArguments = append(m.Functions[1].Body[0].Value.TypeArguments, TypeBool)
		},
		func(m *Module) { m.Functions[1].Body[0].Value.Type = FunctionType([]Type{TypeBool}, TypeBool) },
		func(m *Module) { m.Functions[1].Body[0].Value.TypeArguments = []Type{ParameterType("T")} },
		func(m *Module) {
			m.Functions[0].TypeParameters[0].Constraint = "integer"
			m.Functions[1].Body[0].Value.TypeArguments = []Type{TypeBool}
		},
		func(m *Module) { m.Functions[1].Body[1].Value.TypeArguments = []Type{TypeI64} },
	} {
		bad := genericFunctionValueModule()
		mutate(&bad)
		if Validate(bad) == nil {
			t.Fatal("invalid generic function value accepted", i)
		}
	}
	for _, typ := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), WeakBoxType(TypeI64), TaskType(TypeI64), ChannelType(TypeI64), BoundedBoxType(TypeI64), ArrayType(2, ParameterType("T"))} {
		if genericFunctionValueArgument(typ) {
			t.Fatal("unsafe/unresolved generic function argument accepted", typ)
		}
	}
	f := InferOwnership(m).Functions[0]
	ref := m.Functions[1].Body[0].Value
	if f.Parameters[0].Ownership != OwnershipBorrow {
		t.Fatal("read-only generic contract changed")
	}
	if err := validateFunctionValue(*ref, map[string]Function{"identity": f}); err != nil {
		t.Fatal(err)
	}
	f.Parameters[0].Ownership = OwnershipBorrowMut
	if validateFunctionValue(*ref, map[string]Function{"identity": f}) == nil {
		t.Fatal("mutable borrow escaped through value ABI")
	}
}

func TestGenericFunctionValueTransportAndEmission(t *testing.T) {
	m := genericFunctionValueModule()
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(before)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cpp, []byte("+[](")) || !bytes.Contains(cpp, []byte("identity<std::int64_t>")) || bytes.Contains(cpp, []byte("std::function")) {
		t.Fatal("missing concrete noncapturing value adapter")
	}
	goCode, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goCode), "Identity[int64]") {
		t.Fatal("retained KIR Go emitter lost specialization")
	}
	after, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("emission mutated generic function references", err)
	}
}
