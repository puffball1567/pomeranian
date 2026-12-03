package kir

import (
	"bytes"
	"testing"
)

func TestGenericCallbackConstraintsAndTransport(t *testing.T) {
	p, q := ParameterType("T"), ParameterType("U")
	callback := FunctionType([]Type{p}, p)
	nested := FunctionType([]Type{FunctionType([]Type{p}, q), ArrayType(2, RecordType([]RecordField{{"value", p}}))}, FunctionType([]Type{q}, ArrayType(2, p)))
	if !validFunctionType(nested, map[string]bool{"T": true, "U": true}) || validFunctionType(nested, map[string]bool{"T": true}) {
		t.Fatal("callback parameter scope")
	}
	want := FunctionType([]Type{FunctionType([]Type{TypeI64}, TypeString), ArrayType(2, RecordType([]RecordField{{"value", TypeI64}}))}, FunctionType([]Type{TypeString}, ArrayType(2, TypeI64)))
	if substituteType(nested, map[string]Type{"T": TypeI64, "U": TypeString}) != want {
		t.Fatal("recursive callback substitution")
	}
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "Apply", Symbol: "apply", TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "callback", Type: callback}, {Name: "value", Type: p}}, Result: p, Body: []Statement{ownedReturn(Expression{Op: "indirect-call", Type: p, Arguments: []Expression{ownedVar("callback", callback), ownedVar("value", p)}})}}
		m := testRecordModule()
		m.Functions = append(m.Functions, f)
		data, _, err := Encode(m)
		if (err == nil) != (constraint != "any") {
			t.Fatal("callback proof", constraint, err)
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
			t.Fatal("unstable callback transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	for _, constraint := range []string{"any", "comparable"} {
		context := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, typ := range []Type{callback, FunctionType([]Type{p}, TypeVoid), FunctionType([]Type{callback}, callback), FunctionType([]Type{ArrayType(2, p)}, DynamicArrayType(p))} {
			if genericCallbackValueType(context, typ) != (constraint != "any") {
				t.Fatal("nested copy proof", constraint, typ)
			}
			for _, body := range [][]Statement{
				{ownedDeclare("cb", Expression{Op: "function-nil", Type: typ})},
				{{Op: "block", Body: []Statement{ownedDeclare("cb", Expression{Op: "function-nil", Type: typ})}}},
				{ownedReturn(Expression{Op: "call", Type: TypeI64, TypeArguments: []Type{typ}})},
			} {
				context.Body = body
				if err := validateFunctionGenericCallbacks(context); (err == nil) != (constraint != "any") {
					t.Fatal("typed location proof", constraint, err)
				}
			}
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, typ := range []Type{FunctionType([]Type{ChannelType(TypeI64), p}, p), FunctionType([]Type{RecordType([]RecordField{{"run", FunctionType([]Type{ChannelType(TypeI64)}, TypeI64)}})}, p)} {
		if genericCallbackValueType(f, typ) {
			t.Fatal("symbolic callback admits a capability-bearing record", typ)
		}
	}
	f.Result = RecordType([]RecordField{{"run", callback}})
	if err := validateGenericRecordSignature(f); err != nil {
		t.Fatal("copyable callback record rejected", err)
	}
	if functionComparableValueType(f, f.Result) {
		t.Fatal("copyable callback record became comparable")
	}
	if genericFunctionValueArgument(callback) {
		t.Fatal("unresolved generic function reference became concrete")
	}
}
