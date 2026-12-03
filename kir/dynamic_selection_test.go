package kir

import (
	"strings"
	"testing"
)

func TestDynamicSelectionValidationAndEmission(t *testing.T) {
	for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeF32, TypeF64, TypeString} {
		array := DynamicArrayType(element)
		input := ownedVar("input", array)
		for _, op := range []string{"array-filter", "array-find", "array-findLast", "array-findOr", "array-findLastOr"} {
			result := dynamicArrayResult(element)
			if op == "array-filter" {
				result = array
			}
			if arrayAlgorithmArity(op) == 3 {
				result = element
			}
			callback := Expression{Op: "function-ref", Target: "predicate", Type: FunctionType([]Type{TypeString, element, TypeI64}, TypeBool)}
			e := Expression{Op: op, Type: result, Arguments: []Expression{input, callback}}
			args := []string{"input()", "callback()"}
			if arrayAlgorithmArity(op) == 3 {
				e.Arguments = append(e.Arguments, ownedVar("fallback", element))
				args = append(args, "fallback()")
			}
			e.Arguments = append(e.Arguments, Expression{Op: "string-literal", Type: TypeString, Value: "61"})
			args = append(args, "capture()")
			if err := validateArrayAlgorithm(e); err != nil {
				t.Fatal(element, op, err)
			}
			code := emitCPPArrayAlgorithm(e, args)
			if strings.Contains(code, "kir_trap") || strings.Count(code, "input()") != 1 || strings.Count(code, "callback()") != 1 || strings.Count(code, "capture()") != 1 || strings.Index(code, "input()") > strings.Index(code, "callback()") || strings.Index(code, "callback()") > strings.Index(code, "capture()") || !strings.Contains(code, "const "+cppType(element)+" kir_select_value") {
				t.Fatal("selection snapshot/proxy/order", element, op, code)
			}
			if arrayAlgorithmArity(op) == 3 && (strings.Count(code, "fallback()") != 1 || strings.Index(code, "capture()") > strings.Index(code, "fallback()") || strings.Index(code, "fallback()") > strings.Index(code, "for (")) {
				t.Fatal("fallback must be eager after environment", code)
			}
			if op == "array-filter" && strings.Contains(code, ".reserve(") {
				t.Fatal("filter preallocates for nonmatches", code)
			}
			for _, mutate := range []func(*Expression){
				func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Type = TypeVoid }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
				func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Arguments[1].Op = "variable"; e.Arguments[1].Name = "nullable" },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{element, TypeU32}, TypeBool) },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&bad)
				if err := validateArrayAlgorithm(bad); err == nil {
					t.Fatal("invalid selection accepted", element, op)
				}
			}
			if arrayAlgorithmArity(op) == 3 {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				bad.Arguments[2].Type = ArrayType(1, element)
				if err := validateArrayAlgorithm(bad); err == nil {
					t.Fatal("wrong fallback type accepted")
				}
			}
		}
	}
	if err := validateArrayAlgorithm(Expression{Op: "array-filter", Type: ArrayType(1, TypeI64), Arguments: []Expression{{Type: ArrayType(1, TypeI64)}, {Type: FunctionType([]Type{TypeI64}, TypeBool)}}}); err == nil {
		t.Fatal("variable-length filter accepted a fixed-array shape")
	}
}

func TestDynamicSelectionOwnershipBoundary(t *testing.T) {
	ownerType, array := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{
		"input":   {Symbol: "input", Result: array, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipBorrow}}},
		"consume": {Symbol: "consume", Result: TypeI64, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipConsume}}},
	}
	for _, op := range []string{"array-filter", "array-find", "array-findLast", "array-findOr", "array-findLastOr"} {
		result := dynamicArrayResult(TypeI64)
		if op == "array-filter" {
			result = array
		}
		if arrayAlgorithmArity(op) == 3 {
			result = TypeI64
		}
		e := Expression{Op: op, Type: result, Arguments: []Expression{ownedCall("input", array, owner), {Op: "function-ref", Target: "predicate", Type: FunctionType([]Type{TypeI64}, TypeBool)}}}
		if arrayAlgorithmArity(op) == 3 {
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "0"})
		}
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if err := validateOwnershipValue(e, &flow, functions); err != nil {
			t.Fatal(op, err)
		}
		observed := e
		if op == "array-filter" {
			observed = Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{e}}
		} else if arrayAlgorithmArity(op) == 2 {
			observed = Expression{Op: "record-field", Name: "value", Type: TypeI64, Arguments: []Expression{e}}
		}
		if err := validateOwnershipValue(effectBinary("+", TypeI64, observed, ownedCall("consume", TypeI64, owner)), &flow, functions); err == nil {
			t.Fatal("selection hides enclosing borrow", op)
		}
		flow.moved["owner"] = true
		if err := validateOwnershipValue(e, &flow, functions); err == nil {
			t.Fatal("selection forgot prior consume", op)
		}
	}
}
