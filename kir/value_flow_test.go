package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestMapConditionalTransport(t *testing.T) {
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "number", "floating"} {
		p := ParameterType("T")
		table := MapType(TypeString, DynamicArrayType(p))
		m := genericFunctionValueModule()
		m.Memory = MemoryHosted
		choice := selectValue(ownedVar("flag", TypeBool), ownedVar("a", table), ownedVar("b", table))
		m.Functions = append(m.Functions, Function{Name: "Choose", Symbol: "choose_map", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Parameters: []Value{{Name: "flag", Type: TypeBool}, {Name: "a", Type: table}, {Name: "b", Type: table}}, Result: table, Body: []Statement{ownedReturn(choice)}})
		data, _, err := Encode(m)
		if (err == nil) != (bound != "any") {
			t.Fatal(bound, err)
		}
		if err != nil {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("conditional transport", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !strings.Contains(string(cpp), " ? ") {
			t.Fatal("lazy Map conditional lowering", err)
		}
	}
}

func TestDeferredRecursiveCopyProof(t *testing.T) {
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		p := ParameterType("U")
		typ := RecordType([]RecordField{{"fn", FunctionType([]Type{p}, MapType(TypeBool, p))}, {"rows", DynamicArrayType(MapType(TypeString, p))}})
		m := genericDeferredModule(typ)
		m.Functions[2].TypeParameters = []TypeParameter{{Name: "U", Constraint: bound}}
		data, _, err := Encode(m)
		if (err == nil) != (bound != "any") {
			t.Fatal(bound, err)
		}
		if err != nil {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(bound, err)
		}
		if !functionDeferredSnapshotType(m.Functions[2], typ, 0) || deferredSnapshotType(typ, 0) {
			t.Fatal("snapshot ignored its enclosing proof", bound)
		}
	}
	for _, leaf := range []Type{ScalarRefType(TypeI64), OwnedScalarType(TypeI64), SharedBoxType(TypeI64), ChannelType(TypeI64), TaskType(TypeI64)} {
		for _, shape := range []Type{MapType(TypeString, leaf), FunctionType([]Type{leaf}, TypeVoid), FunctionType(nil, leaf), RecordType([]RecordField{{"rows", ArrayType(0, MapType(TypeBool, leaf))}})} {
			if deferredSnapshotType(shape, 0) {
				t.Fatal("capability hidden in retained value", shape)
			}
		}
	}
	deep := TypeI64
	for i := 0; i < 36; i++ {
		deep = MapType(TypeBool, deep)
	}
	if deferredSnapshotType(deep, 0) {
		t.Fatal("deferred Map chain reset storage budget")
	}
}

func TestCopyBoundedDiscard(t *testing.T) {
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		typ := ParameterType("T")
		callee := Function{Name: "DiscardIdentity", Symbol: "discard_identity", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Parameters: []Value{{Name: "v", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("v", typ))}}
		value := Expression{Op: "call", Type: typ, Target: callee.Symbol, TypeArguments: []Type{typ}, Arguments: []Expression{ownedVar("v", typ)}}
		caller := Function{Name: "Ignore", Symbol: "discard_bounded", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Parameters: []Value{{Name: "v", Type: typ}}, Result: TypeVoid, Body: []Statement{{Op: "discard", Value: &value}, {Op: "return"}}}
		m := genericFunctionValueModule()
		m.Functions = append(m.Functions, callee, caller)
		_, _, err := Encode(m)
		if (err == nil) != (bound != "any") {
			t.Fatal("discard ignored universal copy bound", bound, err)
		}
		if err == nil {
			if _, err = EmitCPP(m); err != nil {
				t.Fatal(bound, err)
			}
		}
	}
}
