package kir

import (
	"bytes"
	"testing"
)

func TestGenericReferenceContextAndTransport(t *testing.T) {
	p := ParameterType("T")
	callback := FunctionType([]Type{p}, p)
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		m := genericFunctionValueModule()
		f := Function{Name: "Factory", Symbol: "factory", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Result: callback,
			Body: []Statement{ownedReturn(Expression{Op: "function-ref", Type: callback, Target: "identity", TypeArguments: []Type{p}})}}
		m.Functions = append(m.Functions, f)
		data, _, err := Encode(m)
		if (err == nil) != (bound != "any") {
			t.Fatal("context copy proof", bound, err)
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
			t.Fatal("unstable contextual reference transport", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !bytes.Contains(cpp, []byte("identity<T>")) || bytes.Contains(cpp, []byte("std::function")) {
			t.Fatal("missing instantiated capture-free reference", err)
		}
	}
	context := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, typ := range []Type{p, ArrayType(2, p), DynamicArrayType(p), RecordType([]RecordField{{"v", p}}), callback, FunctionType([]Type{callback}, callback)} {
		if !genericFunctionReferenceArgument(context, typ) || genericFunctionReferenceArgument(Function{}, typ) {
			t.Fatal("nested reference scope/copy proof", typ)
		}
	}
	for _, typ := range []Type{ParameterType("Missing"), ArrayType(0, ParameterType("Missing")), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64), RecordType([]RecordField{{"v", p}, {"owner", OwnedScalarType(TypeI64)}}), FunctionType([]Type{p, ChannelType(TypeI64)}, p)} {
		if genericFunctionReferenceArgument(context, typ) {
			t.Fatal("unsafe or undeclared type argument accepted", typ)
		}
	}
	target := InferOwnership(genericFunctionValueModule()).Functions[0]
	ref := Expression{Op: "function-ref", Target: "identity", Type: callback, TypeArguments: []Type{p}}
	coalesced := Expression{Op: "function-coalesce", Type: callback, Arguments: []Expression{{Op: "function-nil", Type: callback}, ref}}
	if err := validateFunctionCoalesce(coalesced); err != nil {
		t.Fatal("scoped reference coalescing rejected", err)
	}
	bad := coalesced
	bad.Arguments = append([]Expression(nil), coalesced.Arguments...)
	bad.Arguments[1].TypeArguments = []Type{OwnedScalarType(TypeI64)}
	if validateFunctionCoalesce(bad) == nil {
		t.Fatal("coalescing admitted a resource specialization")
	}
	target.TypeParameters[0].Constraint = "integer"
	if validateFunctionValueForFunction(context, ref, map[string]Function{"identity": target}) == nil {
		t.Fatal("insufficient caller constraint forwarded")
	}
	context.TypeParameters[0].Constraint = "integer"
	if err := validateFunctionValueForFunction(context, ref, map[string]Function{"identity": target}); err != nil {
		t.Fatal(err)
	}
	target.Parameters[0].Ownership = OwnershipBorrowMut
	if validateFunctionValueForFunction(context, ref, map[string]Function{"identity": target}) == nil {
		t.Fatal("mutable-borrow value adapter escaped")
	}
	// A phantom parameter still belongs to the caller's scope and proof domain.
	target = Function{Symbol: "phantom", TypeParameters: []TypeParameter{{Name: "P", Constraint: "any"}}, Result: TypeI64}
	ref = Expression{Op: "function-ref", Target: "phantom", Type: FunctionType(nil, TypeI64), TypeArguments: []Type{ParameterType("Missing")}}
	if validateFunctionValueForFunction(context, ref, map[string]Function{"phantom": target}) == nil {
		t.Fatal("undeclared phantom argument accepted")
	}
	for _, bound := range []string{"any", "comparable"} {
		m := genericFunctionValueModule()
		ghost := Function{Name: "Ghost", Symbol: "ghost", TypeParameters: []TypeParameter{{Name: "P", Constraint: "any"}}, Result: TypeI64,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}}
		fn := FunctionType(nil, TypeI64)
		reference := Expression{Op: "function-ref", Target: "ghost", Type: fn, TypeArguments: []Type{p}}
		factory := Function{Name: "PhantomFactory", Symbol: "phantom_factory", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Result: fn,
			Body: []Statement{ownedReturn(Expression{Op: "function-coalesce", Type: fn, Arguments: []Expression{{Op: "function-nil", Type: fn}, reference}})}}
		m.Functions = append(m.Functions, ghost, factory)
		if err := Validate(m); (err == nil) != (bound == "comparable") {
			t.Fatal("coalesced phantom argument lost its caller proof", bound, err)
		}
	}
}
