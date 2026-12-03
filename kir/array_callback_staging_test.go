package kir

import "testing"

func TestArrayCallbackOperandStaging(t *testing.T) {
	e := callbackStageMap()
	e.Op = "array-map"
	e.Arguments = append([]Expression(nil), e.Arguments...)
	e.Arguments[0].Type = DynamicArrayType(TypeI64)
	fs := callbackStageFunctions()
	makeValue := fs["make"]
	makeValue.Result = e.Arguments[0].Type
	fs["make"] = makeValue
	flow := callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err != nil {
		t.Fatal("independent array and callback snapshots retained transient borrows", err)
	}
	makeValue.Parameters = append([]Value(nil), makeValue.Parameters...)
	makeValue.Parameters[0].Ownership = OwnershipConsume
	fs["make"] = makeValue
	flow = callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err == nil {
		t.Fatal("snapshot staging hid a consumed input factory argument")
	}
}

func TestArrayFoldCaptureBeforeSeedOwnership(t *testing.T) {
	c := ownedVar("c", OwnedScalarType(TypeI64))
	for _, input := range []Type{ArrayType(1, TypeI64), DynamicArrayType(TypeI64)} {
		for _, op := range []string{"array-reduce", "array-reduceRight"} {
			e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{
				ownedVar("xs", input),
				{Op: "function-ref", Target: "callback", Type: FunctionType([]Type{TypeI64, TypeI64, TypeI64}, TypeI64)},
				ownedRead(c), ownedCall("consume", TypeI64, c),
			}}
			flow := callbackStageFlow()
			if err := validateOwnershipValue(e, &flow, callbackStageFunctions()); err == nil {
				t.Fatal(op, "seed used owner consumed by captures", input)
			}
			e.Arguments[2], e.Arguments[3] = e.Arguments[3], e.Arguments[2]
			flow = callbackStageFlow()
			if err := validateOwnershipValue(e, &flow, callbackStageFunctions()); err != nil {
				t.Fatal(op, "capture snapshot did not finish before seed", input, err)
			}
		}
	}
}

func TestArrayCallbackStagingRequiresCopyProof(t *testing.T) {
	e := callbackStageMap()
	e.Op = "array-map"
	e.Arguments = append([]Expression(nil), e.Arguments...)
	if stagedArrayAlgorithm(Function{}, e) {
		t.Fatal("owner container admitted as independent snapshot")
	}
	e.Arguments[0].Type = DynamicArrayType(TypeI64)
	if !stagedArrayAlgorithm(Function{}, e) {
		t.Fatal("closed copyable snapshot rejected")
	}
	e.Arguments[2].Type = ScalarRefType(TypeI64)
	if stagedArrayAlgorithm(Function{}, e) {
		t.Fatal("borrowed capture admitted")
	}
}

func TestArrayCallbackStagingGenericScope(t *testing.T) {
	tparam := ParameterType("T")
	e := Expression{Op: "array-map", Type: DynamicArrayType(tparam), Arguments: []Expression{
		{Op: "variable", Name: "xs", Type: DynamicArrayType(tparam)},
		{Op: "function-ref", Target: "identity", Type: FunctionType([]Type{tparam}, tparam)},
	}}
	for _, constraint := range []string{"comparable", "any"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		flow := callbackStageFlow()
		flow.function = f
		if stagedArrayAlgorithm(flow.function, e) != (constraint == "comparable") {
			t.Fatal("wrong generic copy proof", constraint)
		}
		nested := copyOwnershipFlow(flow)
		if stagedArrayAlgorithm(nested.function, e) != (constraint == "comparable") {
			t.Fatal("branch lost generic scope", constraint)
		}
	}
}
