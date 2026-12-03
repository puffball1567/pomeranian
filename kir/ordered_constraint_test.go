package kir

import (
	"bytes"
	"testing"
)

func TestOrderedConstraintValidationAndTransport(t *testing.T) {
	p := ParameterType("T")
	f := Function{Name: "Less", Symbol: "less", TypeParameters: []TypeParameter{{Name: "T", Constraint: "ordered"}}, Parameters: []Value{{Name: "a", Type: p}, {Name: "b", Type: p}}, Result: TypeBool, Body: []Statement{ownedReturn(effectBinary("<", TypeBool, ownedVar("a", p), ownedVar("b", p)))}}
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		if !satisfiesTypeParameterConstraint(f, typ, "ordered") {
			t.Fatal("ordered value rejected", typ)
		}
	}
	for _, typ := range []Type{TypeBool, TypeC64, TypeC128, ArrayType(2, TypeI64), DynamicArrayType(TypeI64), RecordType([]RecordField{{Name: "n", Type: TypeI64}}), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), WeakBoxType(TypeI64), TaskType(TypeI64), BoundedBoxType(TypeI64), FunctionType(nil, TypeI64)} {
		if satisfiesTypeParameterConstraint(f, typ, "ordered") {
			t.Fatal("nonordered value accepted", typ)
		}
	}
	for _, constraint := range []string{"any", "comparable", "integer", "signedInteger", "unsignedInteger", "ordered"} {
		context := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		want := constraint != "any" && constraint != "comparable"
		if satisfiesTypeParameterConstraint(context, p, "ordered") != want {
			t.Fatal("incorrect forwarding", constraint)
		}
	}
	if !satisfiesTypeParameterConstraint(f, p, "comparable") || !scalarLoopValueType(f, DynamicArrayType(p)) {
		t.Fatal("ordered lost comparable/copyable proof")
	}
	choice := selectValue(effectBool(true), ownedVar("a", p), ownedVar("b", p))
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "comparable", "ordered", "any"} {
		context := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		if got := validateFunctionSelect(context, choice); (got == nil) != (constraint != "any") {
			t.Fatal("generic conditional copyability", constraint, got)
		}
	}
	if validateSelect(choice) == nil || validateFunctionSelect(Function{}, choice) == nil {
		t.Fatal("context-free generic result accepted")
	}
	for _, operator := range []string{"==", "!=", "<", "<=", ">", ">="} {
		if !validBinaryForFunction(f, effectBinary(operator, TypeBool, ownedVar("a", p), ownedVar("b", p))) {
			t.Fatal(operator)
		}
	}
	for _, operator := range []string{"+", "-", "*", "/", "&", "<<", "&&"} {
		if validBinaryForFunction(f, effectBinary(operator, p, ownedVar("a", p), ownedVar("b", p))) {
			t.Fatal("noncomparison admitted", operator)
		}
	}
	call := ownedCall("less", TypeBool, Expression{Op: "constant", Type: TypeI64, Value: "1"}, Expression{Op: "constant", Type: TypeI64, Value: "2"})
	call.TypeArguments = []Type{TypeI64}
	m := Module{Version: Version, Name: "ordered", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeBool, Body: []Statement{ownedReturn(call)}}}}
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
		t.Fatal("unstable ordered KIR", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("template <kir_ordered T>")) || !bytes.Contains(cpp, []byte("#include <string>")) {
		t.Fatal("missing standalone ordered concept", err)
	}
	goSource, err := EmitGo(decoded, "ordered")
	if err != nil || !bytes.Contains(goSource, []byte("~float32 | ~float64 | ~string")) {
		t.Fatal("retained KIR Go constraint emission", err)
	}
	for _, constraint := range []string{"any", "comparable"} {
		bad := decoded
		bad.Functions = append([]Function(nil), decoded.Functions...)
		bad.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: constraint}}
		if err := Validate(bad); err == nil {
			t.Fatal("invalid generic comparison accepted", constraint)
		}
	}
}
