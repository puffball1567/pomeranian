package kir

import (
	"bytes"
	"testing"
)

func TestGenericCollectionAlgorithmConstraints(t *testing.T) {
	p := ParameterType("T")
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, accumulator := range []Type{p, ArrayType(2, p), DynamicArrayType(p), RecordType([]RecordField{{"v", p}}), FunctionType([]Type{p}, p)} {
			for _, op := range []string{"array-reduce", "array-reduceRight"} {
				e := Expression{Op: op, Type: accumulator, Arguments: []Expression{{Type: DynamicArrayType(p)}, {Op: "function-ref", Type: FunctionType([]Type{accumulator, p, TypeI64}, accumulator)}, {Type: accumulator}}}
				if err := validateArrayAlgorithmForFunction(f, e); (err == nil) != (constraint != "any") {
					t.Fatal("accumulator proof", constraint, accumulator, op, err)
				}
				// Captures must use the enclosing proof even when output is concrete.
				e = Expression{Op: "array-map", Type: DynamicArrayType(TypeI64), Arguments: []Expression{{Type: DynamicArrayType(TypeI64)}, {Op: "function-ref", Type: FunctionType([]Type{accumulator, TypeI64}, TypeI64)}, {Type: accumulator}}}
				if err := validateArrayAlgorithmForFunction(f, e); (err == nil) != (constraint != "any") {
					t.Fatal("capture proof", constraint, accumulator, err)
				}
			}
		}
		for _, dynamic := range []bool{false, true} {
			array := ArrayType(4, TypeI64)
			if dynamic {
				array = DynamicArrayType(TypeI64)
			}
			for _, op := range []string{"array-toSorted", "array-toSortedBy"} {
				parameters := []Type{TypeI64}
				want := integerParameterConstraint(constraint)
				if op == "array-toSorted" {
					parameters = append(parameters, TypeI64)
					want = constraint == "signedInteger"
				}
				e := Expression{Op: op, Type: array, Arguments: []Expression{{Type: array}, {Op: "function-ref", Type: FunctionType(parameters, p)}}}
				if err := validateArrayAlgorithmForFunction(f, e); (err == nil) != want {
					t.Fatal("sort result constraint", constraint, dynamic, op, err)
				}
			}
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, bad := range []Type{ParameterType("Missing"), ArrayType(0, ParameterType("Missing")), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), RecordType([]RecordField{{"v", p}, {"owner", OwnedScalarType(TypeI64)}})} {
		e := Expression{Op: "array-reduce", Type: bad, Arguments: []Expression{{Type: DynamicArrayType(TypeI64)}, {Op: "function-ref", Type: FunctionType([]Type{bad, TypeI64}, bad)}, {Type: bad}}}
		if validateArrayAlgorithmForFunction(f, e) == nil {
			t.Fatal("unproved accumulator accepted", bad)
		}
	}
	// A nullable parameter remains insufficient even with constrained slots.
	e := Expression{Op: "array-reduce", Type: p, Arguments: []Expression{{Type: DynamicArrayType(p)}, {Op: "variable", Type: FunctionType([]Type{p, p}, p)}, {Type: p}}}
	if validateArrayAlgorithmForFunction(f, e) == nil {
		t.Fatal("nullable generic callback accepted")
	}
}

func TestGenericCollectionCaptureTransport(t *testing.T) {
	p := ParameterType("T")
	fn := FunctionType([]Type{p, TypeI64, TypeI64}, TypeI64)
	m := genericFunctionValueModule()
	m.Memory = MemoryHosted
	target := Function{Name: "Captured", Symbol: "captured", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}},
		Parameters: []Value{{Name: "capture", Type: p}, {Name: "accumulator", Type: TypeI64}, {Name: "element", Type: TypeI64}}, Result: TypeI64,
		Body: []Statement{ownedReturn(effectBinary("+", TypeI64, ownedVar("accumulator", TypeI64), ownedVar("element", TypeI64)))}}
	fold := Function{Name: "FoldCaptured", Symbol: "fold_captured", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}},
		Parameters: []Value{{Name: "values", Type: DynamicArrayType(TypeI64)}, {Name: "capture", Type: p}}, Result: TypeI64,
		Body: []Statement{ownedReturn(Expression{Op: "array-reduce", Type: TypeI64, Arguments: []Expression{
			ownedVar("values", DynamicArrayType(TypeI64)), {Op: "function-ref", Target: "captured", Type: fn, TypeArguments: []Type{p}},
			{Op: "constant", Type: TypeI64, Value: "0"}, ownedVar("capture", p),
		}})}}
	m.Functions = append(m.Functions, target, fold)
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
		t.Fatal("unstable generic capture transport", err)
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	m.Functions[len(m.Functions)-1].TypeParameters[0].Constraint = "any"
	if Validate(m) == nil {
		t.Fatal("unproved capture admitted by module validation")
	}
}
