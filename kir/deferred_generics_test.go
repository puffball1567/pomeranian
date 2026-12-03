package kir

import (
	"bytes"
	"strings"
	"testing"
)

func genericDeferredModule(typ Type) Module {
	parameter := ParameterType("T")
	m := deferredTestModule()
	m.Memory = MemoryHosted
	m.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
	m.Functions[0].Parameters[0].Type = parameter
	m.Functions[1].Body = m.Functions[1].Body[1:]
	call := Expression{Op: "call", Type: TypeVoid, Target: "cleanup", TypeArguments: []Type{typ}, Arguments: []Expression{{Op: "variable", Name: "value", Type: typ}}}
	m.Functions = append(m.Functions, Function{Name: "Schedule", Symbol: "schedule", Result: TypeVoid, Parameters: []Value{{Name: "value", Type: typ}}, Body: []Statement{{Op: "defer", Value: &call}, {Op: "return"}}})
	return m
}

func TestDeferredGenericInstantiation(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeBool, TypeF32, TypeF64, TypeString, ArrayType(2, TypeString), DynamicArrayType(TypeString), RecordType([]RecordField{{"text", TypeString}}), MapType(TypeString, DynamicArrayType(TypeString)), FunctionType(nil, TypeVoid), RecordType([]RecordField{{"fn", FunctionType(nil, MapType(TypeBool, TypeI64))}})} {
		m := genericDeferredModule(typ)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(typ, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("generic deferred transport changed", typ, err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !strings.Contains(string(cpp), "::cleanup<"+cppType(typ)+">(kir_snapshot_0)") {
			t.Fatal("concrete type arguments lost from deferred invocation", typ, err)
		}
	}
}

func TestDeferredGenericRejections(t *testing.T) {
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Functions[2].Body[0].Value.TypeArguments = nil },
		func(m *Module) {
			m.Functions[2].Body[0].Value.TypeArguments = append(m.Functions[2].Body[0].Value.TypeArguments, TypeI64)
		},
		func(m *Module) { m.Functions[2].Body[0].Value.TypeArguments[0] = TypeBool },
		func(m *Module) { m.Functions[0].TypeParameters[0].Constraint = "integer" },
		func(m *Module) { m.Functions[0].Throws = true },
	} {
		m := genericDeferredModule(TypeString)
		mutate(&m)
		if err := Validate(m); err == nil {
			t.Fatal("invalid generic deferred signature accepted")
		}
	}
	for _, typ := range []Type{FunctionType([]Type{ChannelType(TypeI64)}, TypeVoid)} {
		m := genericDeferredModule(typ)
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "snapshots") {
			t.Fatal("non-snapshot generic capture not rejected at lifetime boundary", typ, err)
		}
	}
	for _, typ := range []Type{FunctionType([]Type{ScalarRefType(TypeI64)}, TypeVoid), MapType(TypeString, OwnedScalarType(TypeI64))} {
		if err := Validate(genericDeferredModule(typ)); err == nil {
			t.Fatal("invalid snapshot storage signature accepted", typ)
		}
	}
	// Generic declarations cannot retain an unresolved T. A valid caller is
	// not permission to assume that every possible specialization is copyable.
	m := genericDeferredModule(ParameterType("U"))
	m.Functions[2].TypeParameters = []TypeParameter{{Name: "U", Constraint: "any"}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "snapshots") {
		t.Fatal("unresolved snapshot accepted", err)
	}
}
