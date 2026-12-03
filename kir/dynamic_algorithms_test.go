package kir

import (
	"strings"
	"testing"
)

func TestDynamicAlgorithmsValidationAndEmission(t *testing.T) {
	for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeF32, TypeF64, TypeString} {
		array := DynamicArrayType(element)
		input := Expression{Op: "dynamic-new", Type: array}
		for _, op := range []string{"array-map", "array-reduce", "array-reduceRight", "array-every", "array-some", "array-findIndex", "array-findLastIndex", "array-countIf", "array-forEach"} {
			result, callbackResult := TypeI64, TypeBool
			params := []Type{element, TypeI64}
			if op == "array-map" {
				result, callbackResult = array, element
			}
			if op == "array-forEach" {
				result, callbackResult = TypeVoid, TypeVoid
			}
			if op == "array-every" || op == "array-some" {
				result = TypeBool
			}
			if arrayAlgorithmArity(op) == 3 {
				params = []Type{TypeI64, element, TypeI64}
				callbackResult = TypeI64
			}
			callback := Expression{Op: "function-ref", Type: FunctionType(params, callbackResult), Target: "callback"}
			e := Expression{Op: op, Type: result, Arguments: []Expression{input, callback}}
			args := []string{"input()", "callback()"}
			if arrayAlgorithmArity(op) == 3 {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "7"})
				args = append(args, "seed()")
			}
			if err := validateArrayAlgorithm(e); err != nil {
				t.Fatal(element, op, err)
			}
			code := emitCPPArrayAlgorithm(e, args)
			if strings.Contains(code, "kir_trap") || strings.Count(code, "input()") != 1 || strings.Count(code, "callback()") != 1 || strings.Index(code, "input()") > strings.Index(code, "callback()") || !strings.Contains(code, "const "+cppType(element)+" kir_algo_value") {
				t.Fatal("snapshot/callback/proxy emission", op, code)
			}
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			bad.Arguments[1] = Expression{Op: "variable", Type: callback.Type, Name: "possibly_null"}
			if err := validateArrayAlgorithm(bad); err == nil {
				t.Fatal("nullable callback accepted", op)
			}
			for _, mutate := range []func(*Expression){func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }, func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeString, TypeU32}, callbackResult) }} {
				bad = e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&bad)
				if err := validateArrayAlgorithm(bad); err == nil {
					t.Fatal("invalid algorithm accepted", element, op)
				}
			}
		}
	}
}

func TestDynamicAlgorithmCallbackProofAndStaging(t *testing.T) {
	fn := FunctionType([]Type{TypeI64}, TypeI64)
	ref := Expression{Op: "function-ref", Type: fn, Target: "identity"}
	nilfn := Expression{Op: "function-nil", Type: fn}
	unknown := Expression{Op: "variable", Type: fn, Name: "callback"}
	for _, e := range []Expression{ref, selectValue(effectBool(true), ref, ref), {Op: "function-coalesce", Type: fn, Arguments: []Expression{unknown, ref}}, {Op: "function-coalesce", Type: fn, Arguments: []Expression{ref, nilfn}}} {
		if !nonnullAlgorithmCallback(e) {
			t.Fatal("non-null proof rejected", e.Op)
		}
	}
	for _, e := range []Expression{nilfn, unknown, selectValue(effectBool(true), ref, nilfn), {Op: "function-coalesce", Type: fn, Arguments: []Expression{unknown, nilfn}}} {
		if nonnullAlgorithmCallback(e) {
			t.Fatal("possible null accepted", e.Op)
		}
	}
	array := DynamicArrayType(TypeI64)
	callback := Expression{Op: "function-ref", Type: FunctionType([]Type{TypeString, TypeI64, TypeI64}, TypeI64), Target: "fold"}
	e := Expression{Op: "array-reduce", Type: TypeI64, Arguments: []Expression{{Op: "variable", Type: array, Name: "values"}, callback, effectConstant(3), {Op: "string-literal", Type: TypeString, Value: "61"}}}
	e.Arguments[2] = Expression{Op: "constant", Type: TypeI64, Value: "3"}
	if err := validateArrayAlgorithm(e); err != nil {
		t.Fatal(err)
	}
	code := emitCPPArrayAlgorithm(e, []string{"input()", "callback()", "seed()", "capture()"})
	if strings.Index(code, "input()") > strings.Index(code, "callback()") || strings.Index(code, "callback()") > strings.Index(code, "capture()") || strings.Index(code, "capture()") > strings.Index(code, "seed()") {
		t.Fatal("environment/seed ordering", code)
	}
	if needsCPPSequencing(e, map[string]bool{"fold": true}) || !expressionHasForeignEffects(e, map[string]bool{}) {
		t.Fatal("algorithm effects/staging classification lost")
	}
}
