package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFixedArrayFilterContract(t *testing.T) {
	types := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeF32, TypeF64, TypeString,
		ArrayType(2, TypeString), DynamicArrayType(TypeString), RecordType([]RecordField{{"items", DynamicArrayType(TypeString)}}), FunctionType([]Type{TypeI64}, TypeI64)}
	for _, element := range types {
		for _, n := range []uint64{0, 1, 4} {
			e := Expression{Op: "array-filter", Type: DynamicArrayType(element), Arguments: []Expression{
				{Type: ArrayType(n, element)}, {Op: "function-ref", Type: FunctionType([]Type{TypeString, element, TypeI64}, TypeBool)},
				{Op: "string-literal", Type: TypeString, Value: "61"},
			}}
			if err := validateArrayAlgorithm(e); err != nil {
				t.Fatal(element, n, err)
			}
			code := emitCPPArrayAlgorithm(e, []string{"input()", "callback()", "capture()"})
			if strings.Count(code, "input()") != 1 || strings.Count(code, "callback()") != 1 || strings.Count(code, "capture()") != 1 || strings.Index(code, "input()") > strings.Index(code, "callback()") || strings.Index(code, "callback()") > strings.Index(code, "capture()") || !strings.Contains(code, "const auto kir_select_input") || !strings.Contains(code, "const "+cppType(element)+" kir_select_value") || strings.Contains(code, "kir_trap") || strings.Contains(code, ".reserve(") {
				t.Fatal("filter snapshot/order/allocation contract", element, n, code)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Type = ArrayType(n, element) },
				func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, element) },
				func(e *Expression) { e.Arguments[1].Op = "variable" },
				func(e *Expression) {
					e.Arguments[1].Type = FunctionType([]Type{TypeString, element, TypeU32}, TypeBool)
				},
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeString, element}, TypeI64) },
				func(e *Expression) { e.Arguments[2].Type = TypeI64 },
				func(e *Expression) { e.TypeArguments = []Type{element} },
				func(e *Expression) { e.Name = "extra" },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				change(&bad)
				if validateArrayAlgorithm(bad) == nil {
					t.Fatal("invalid fixed filter accepted", element, n)
				}
			}
		}
	}
}

func TestFixedArrayFilterCopyBounds(t *testing.T) {
	p := ParameterType("T")
	for _, bound := range []string{"any", "comparable", "ordered", "number", "integer", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}}
		for _, element := range []Type{p, ArrayType(0, p), DynamicArrayType(p), RecordType([]RecordField{{"v", p}}), FunctionType([]Type{p}, p)} {
			e := Expression{Op: "array-filter", Type: DynamicArrayType(element), Arguments: []Expression{{Type: ArrayType(0, element)}, {Op: "function-ref", Type: FunctionType([]Type{element}, TypeBool)}}}
			if err := validateArrayAlgorithmForFunction(f, e); (err == nil) != (bound != "any") {
				t.Fatal("universal copy proof", bound, element, err)
			}
		}
	}
	for _, element := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64), TaskType(TypeI64), MapType(TypeString, OwnedScalarType(TypeI64)), RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})} {
		e := Expression{Op: "array-filter", Type: DynamicArrayType(element), Arguments: []Expression{{Type: ArrayType(0, element)}, {Op: "function-ref", Type: FunctionType([]Type{element}, TypeBool)}}}
		if validateArrayAlgorithm(e) == nil {
			t.Fatal("filter hid a resource in empty storage", element)
		}
	}
}

func TestFixedArrayFilterTransport(t *testing.T) {
	m := genericFunctionValueModule()
	m.Memory = MemoryHosted
	p := ParameterType("T")
	parameters := []TypeParameter{{Name: "T", Constraint: "comparable"}}
	m.Functions = append(m.Functions,
		Function{Name: "Keep", Symbol: "keep", TypeParameters: parameters, Parameters: []Value{{Name: "v", Type: p}}, Result: TypeBool, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeBool, Value: "true"})}},
		Function{Name: "Filter", Symbol: "filter_values", TypeParameters: parameters, Parameters: []Value{{Name: "xs", Type: ArrayType(4, p)}}, Result: DynamicArrayType(p), Body: []Statement{ownedReturn(Expression{Op: "array-filter", Type: DynamicArrayType(p), Arguments: []Expression{
			ownedVar("xs", ArrayType(4, p)), {Op: "function-ref", Target: "keep", Type: FunctionType([]Type{p}, TypeBool), TypeArguments: []Type{p}},
		}})}},
	)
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
		t.Fatal("unstable fixed filter transport", err)
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("owning filter escaped hosted profile")
	}
}

func TestFixedArrayFilterOwnershipBoundary(t *testing.T) {
	ownerType, input := OwnedScalarType(TypeI64), ArrayType(4, TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{
		"input":   {Symbol: "input", Result: input, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipBorrow}}},
		"consume": {Symbol: "consume", Result: TypeI64, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipConsume}}},
	}
	e := Expression{Op: "array-filter", Type: DynamicArrayType(TypeI64), Arguments: []Expression{ownedCall("input", input, owner), {Op: "function-ref", Target: "predicate", Type: FunctionType([]Type{TypeI64}, TypeBool)}}}
	flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(e, &flow, functions); err != nil {
		t.Fatal(err)
	}
	observed := Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{e}}
	if validateOwnershipValue(effectBinary("+", TypeI64, observed, ownedCall("consume", TypeI64, owner)), &flow, functions) == nil {
		t.Fatal("fixed filter hid an enclosing owner borrow")
	}
	flow.moved["owner"] = true
	if validateOwnershipValue(e, &flow, functions) == nil {
		t.Fatal("fixed filter forgot prior owner consumption")
	}
}
