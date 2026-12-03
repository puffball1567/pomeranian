package kir

import (
	"strconv"
	"strings"
	"testing"
)

func TestDynamicFlatMapValidationAndEmission(t *testing.T) {
	types := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeF32, TypeF64, TypeString}
	for _, input := range types {
		for _, output := range types {
			for _, chunk := range []Type{DynamicArrayType(output), ArrayType(0, output), ArrayType(1, output), ArrayType(3, output)} {
				for _, indexed := range []bool{false, true} {
					params := []Type{TypeString, input}
					if indexed {
						params = append(params, TypeI64)
					}
					e := Expression{Op: "array-flatMap", Type: DynamicArrayType(output), Arguments: []Expression{{Type: DynamicArrayType(input)}, {Op: "function-ref", Target: "callback", Type: FunctionType(params, chunk)}, {Op: "string-literal", Type: TypeString, Value: "61"}}}
					if err := validateArrayAlgorithm(e); err != nil {
						t.Fatal(input, output, chunk, indexed, err)
					}
					code := emitCPPArrayAlgorithm(e, []string{"input()", "callback()", "capture()"})
					for _, token := range []string{"input()", "callback()", "capture()", "kir_flatmap_callback("} {
						if strings.Count(code, token) != 1 {
							t.Fatal("repeated callback/operand", code)
						}
					}
					if strings.Index(code, "input()") > strings.Index(code, "callback()") || strings.Index(code, "callback()") > strings.Index(code, "capture()") || strings.Contains(code, "kir_trap") || strings.Contains(code, ".reserve(") || !strings.Contains(code, "const "+cppType(input)+" kir_flatmap_value") ||
						!strings.Contains(code, "if (kir_flatmap_chunk.empty()) continue;") ||
						!strings.Contains(code, "std::make_move_iterator(kir_flatmap_chunk.begin()), std::make_move_iterator(kir_flatmap_chunk.end())") {
						t.Fatal("flatMap snapshot/chunk/lifetime contract", code)
					}
					if strings.Contains(code, "kir_flatmap_result = std::move(kir_flatmap_chunk); continue;") != isDynamicArray(chunk) {
						t.Fatal("only owning chunks may transfer vector storage", code)
					}
					if strings.Contains(code, "static_cast<std::int64_t>(kir_flatmap_index)") != indexed {
						t.Fatal("optional index mismatch", code)
					}
					for _, mutate := range []func(*Expression){
						func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Type = TypeVoid }, func(e *Expression) { e.TypeArguments = []Type{output} },
						func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, input) },
						func(e *Expression) { e.Arguments[1].Op = "variable"; e.Arguments[1].Name = "nullable" },
						func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeString, input, TypeU32}, chunk) },
						func(e *Expression) { e.Arguments[1].Type = FunctionType(params, output) },
					} {
						bad := e
						bad.Arguments = append([]Expression(nil), e.Arguments...)
						mutate(&bad)
						if err := validateArrayAlgorithm(bad); err == nil {
							t.Fatal("invalid flatMap accepted", input, output, chunk, indexed)
						}
					}
					e.Arguments[0].Type = ArrayType(2, input)
					if err := validateArrayAlgorithm(e); err != nil {
						t.Fatal("fixed input", input, output, chunk, indexed, err)
					}
					code = emitCPPArrayAlgorithm(e, []string{"input()", "callback()", "capture()"})
					if !strings.Contains(code, "const auto kir_flatmap_input = input();") ||
						!strings.Contains(code, "const "+cppType(input)+" kir_flatmap_value = kir_flatmap_input[kir_flatmap_index];") {
						t.Fatal("flatMap must use the fixed input directly", code)
					}
					chunkExtent, _, _ := ArrayInfo(chunk)
					if chunkExtent == 0 {
						if strings.Contains(code, ".reserve(") {
							t.Fatal("unknown or empty result extent must not reserve", code)
						}
					} else {
						reservation := "kir_flatmap_result.reserve(" + strconv.FormatUint(2*chunkExtent, 10) + ");"
						if strings.Count(code, reservation) != 1 {
							t.Fatal("fixed flatMap must reserve its exact result extent", code)
						}
					}
				}
			}
		}
	}
	for _, result := range []Type{ArrayType(1, MapType(TypeString, OwnedScalarType(TypeI64))), ArrayType(4097, TypeI64), ArrayType(1, OwnedScalarType(TypeI64)), ArrayType(1, RecordType([]RecordField{{"n", OwnedScalarType(TypeI64)}}))} {
		if _, ok := dynamicFlatMapElement(result); ok {
			t.Fatal("unsupported result chunk", result)
		}
	}
	// Mapping never grants permission to store resource owners.
	if err := validateDynamicAlgorithm(Expression{Op: "array-map", Type: DynamicArrayType(OwnedScalarType(TypeI64)), Arguments: []Expression{{Type: DynamicArrayType(TypeI64)}, {Op: "function-ref", Type: FunctionType([]Type{TypeI64}, OwnedScalarType(TypeI64))}}}); err == nil {
		t.Fatal("map admitted owner storage")
	}
}

func TestDynamicFlatMapOwnershipBoundary(t *testing.T) {
	ownerType, array := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{
		"input":   {Symbol: "input", Result: array, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipBorrow}}},
		"consume": {Symbol: "consume", Result: TypeI64, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipConsume}}},
	}
	for _, chunk := range []Type{array, ArrayType(0, TypeI64), ArrayType(2, TypeI64)} {
		e := Expression{Op: "array-flatMap", Type: array, Arguments: []Expression{ownedCall("input", array, owner), {Op: "function-ref", Target: "callback", Type: FunctionType([]Type{TypeI64}, chunk)}}}
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if err := validateOwnershipValue(e, &flow, functions); err != nil {
			t.Fatal(err)
		}
		observed := Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{e}}
		if err := validateOwnershipValue(effectBinary("+", TypeI64, observed, ownedCall("consume", TypeI64, owner)), &flow, functions); err == nil {
			t.Fatal("flatMap hides alias", chunk)
		}
		flow.moved["owner"] = true
		if err := validateOwnershipValue(e, &flow, functions); err == nil {
			t.Fatal("flatMap forgot consume", chunk)
		}
	}
}
