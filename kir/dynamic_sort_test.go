package kir

import (
	"strings"
	"testing"
)

func TestDynamicSortValidationAndEmission(t *testing.T) {
	elements := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeF32, TypeF64, TypeString}
	for _, element := range elements {
		array := DynamicArrayType(element)
		for _, op := range []string{"array-toSorted", "array-toSortedBy"} {
			results := []Type{TypeI8, TypeI16, TypeI32, TypeI64}
			if op == "array-toSortedBy" {
				results = []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeString}
			}
			for _, result := range results {
				params := []Type{TypeString, element, element}
				if op == "array-toSortedBy" {
					params = []Type{TypeString, element, TypeI64}
				}
				e := Expression{Op: op, Type: array, Arguments: []Expression{{Type: array}, {Op: "function-ref", Target: "callback", Type: FunctionType(params, result)}, {Op: "string-literal", Type: TypeString, Value: "61"}}}
				if err := validateArrayAlgorithm(e); err != nil {
					t.Fatal(element, op, result, err)
				}
				code := emitCPPArrayAlgorithm(e, []string{"input()", "callback()", "capture()"})
				for _, name := range []string{"input()", "callback()", "capture()"} {
					if strings.Count(code, name) != 1 {
						t.Fatal("repeated operand", code)
					}
				}
				if strings.Index(code, "input()") > strings.Index(code, "callback()") || strings.Index(code, "callback()") > strings.Index(code, "capture()") || strings.Contains(code, "std::sort") || strings.Contains(code, "kir_trap") || !strings.Contains(code, "kir_sort_size - kir_sort_width") || !strings.Contains(code, "kir_sort_base = kir_sort_end") {
					t.Fatal("sort order/termination contract", code)
				}
				for _, mutate := range []func(*Expression){
					func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Type = TypeVoid },
					func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
					func(e *Expression) { e.Arguments[1].Op = "variable"; e.Arguments[1].Name = "nullable" },
					func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeString, element}, TypeF64) },
				} {
					bad := e
					bad.Arguments = append([]Expression(nil), e.Arguments...)
					mutate(&bad)
					if err := validateArrayAlgorithm(bad); err == nil {
						t.Fatal("invalid dynamic sort", element, op, result)
					}
				}
			}
		}
	}
}

func TestDynamicSortOwnershipBoundary(t *testing.T) {
	ownerType, array := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{
		"input":   {Symbol: "input", Result: array, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipBorrow}}},
		"consume": {Symbol: "consume", Result: TypeI64, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipConsume}}},
	}
	for _, op := range []string{"array-toSorted", "array-toSortedBy"} {
		params := []Type{TypeI64, TypeI64}
		if op == "array-toSortedBy" {
			params = []Type{TypeI64}
		}
		e := Expression{Op: op, Type: array, Arguments: []Expression{ownedCall("input", array, owner), {Op: "function-ref", Target: "callback", Type: FunctionType(params, TypeI64)}}}
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if err := validateOwnershipValue(e, &flow, functions); err != nil {
			t.Fatal(err)
		}
		observed := Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{e}}
		if err := validateOwnershipValue(effectBinary("+", TypeI64, observed, ownedCall("consume", TypeI64, owner)), &flow, functions); err == nil {
			t.Fatal("sort hides enclosing borrow", op)
		}
		flow.moved["owner"] = true
		if err := validateOwnershipValue(e, &flow, functions); err == nil {
			t.Fatal("sort forgot prior move", op)
		}
	}
}
