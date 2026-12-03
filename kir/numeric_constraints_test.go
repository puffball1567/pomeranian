package kir

import (
	"bytes"
	"testing"
)

func TestNumericConstraintValidationAndTransport(t *testing.T) {
	p := ParameterType("T")
	for _, constraint := range []string{"number", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64} {
			want := constraint == "number" || isFloating(typ)
			if satisfiesTypeParameterConstraint(f, typ, constraint) != want {
				t.Fatal(constraint, typ)
			}
		}
		for _, typ := range []Type{TypeBool, TypeString, TypeC64, TypeC128, ArrayType(2, TypeI64), DynamicArrayType(TypeI64), RecordType([]RecordField{{Name: "x", Type: TypeI64}}), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), TaskType(TypeI64), FunctionType(nil, TypeI64)} {
			if satisfiesTypeParameterConstraint(f, typ, constraint) {
				t.Fatal("non-numeric argument accepted", constraint, typ)
			}
		}
		for _, target := range []string{"comparable", "ordered", "number", constraint} {
			if !satisfiesTypeParameterConstraint(f, p, target) {
				t.Fatal("valid forwarding rejected", constraint, target)
			}
		}
		if !scalarLoopValueType(f, ArrayType(2, p)) || validateFunctionSelect(f, selectValue(effectBool(true), ownedVar("a", p), ownedVar("b", p))) != nil {
			t.Fatal("copyable numeric loop/conditional rejected", constraint)
		}
		for _, op := range []string{"+", "-", "*", "/", "==", "!=", "<", "<=", ">", ">="} {
			result := p
			if orderedComparisonOperator(op) {
				result = TypeBool
			}
			if !validBinaryForFunction(f, effectBinary(op, result, ownedVar("a", p), ownedVar("b", p))) {
				t.Fatal("numeric operator rejected", constraint, op)
			}
		}
		for _, op := range []string{"%", "&", "|", "^", "<<", "&&", "||"} {
			if validBinaryForFunction(f, effectBinary(op, p, ownedVar("a", p), ownedVar("b", p))) {
				t.Fatal("integer-only operator accepted", constraint, op)
			}
		}
		if !validUnaryForFunction(f, "+", p, p) || !validUnaryForFunction(f, "-", p, p) || validUnaryForFunction(f, "~", p, p) {
			t.Fatal("numeric unary operator boundary", constraint)
		}
	}
	for _, actual := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: actual}}}
		if satisfiesTypeParameterConstraint(f, p, "number") != (integerParameterConstraint(actual) || numericParameterConstraint(actual)) || satisfiesTypeParameterConstraint(f, p, "floating") != (actual == "floating") {
			t.Fatal("invalid implication", actual)
		}
	}
	f := Function{Name: "Add", Symbol: "add", TypeParameters: []TypeParameter{{Name: "T", Constraint: "number"}}, Parameters: []Value{{Name: "a", Type: p}, {Name: "b", Type: p}}, Result: p, Body: []Statement{ownedReturn(effectBinary("+", p, ownedVar("a", p), ownedVar("b", p)))}}
	call := ownedCall("add", TypeI64, Expression{Op: "constant", Type: TypeI64, Value: "20"}, Expression{Op: "constant", Type: TypeI64, Value: "22"})
	call.TypeArguments = []Type{TypeI64}
	m := Module{Version: Version, Name: "numeric", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(call)}}}}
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
		t.Fatal("unstable numeric KIR", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("template <kir_number T>")) || !bytes.Contains(cpp, []byte("__FAST_MATH__")) || !bytes.Contains(cpp, []byte("template <kir_floating T> static inline T kir_add")) {
		t.Fatal("missing numeric or latent IEEE profile", err)
	}
	goSource, err := EmitGo(decoded, "numeric")
	if err != nil || !bytes.Contains(goSource, []byte("~float32 | ~float64]")) {
		t.Fatal("retained KIR numeric union emission", err)
	}
}
