package kir

import (
	"fmt"
	"strings"
)

func isArrayAlgorithm(op string) bool {
	return dynamicAlgorithmOperation(op)
}

func validateArrayAlgorithm(e Expression) error {
	return validateArrayAlgorithmForFunction(Function{}, e)
}

func validateArrayAlgorithmForFunction(function Function, e Expression) error {
	arity := arrayAlgorithmArity(e.Op)
	if len(e.Arguments) < arity {
		return fmt.Errorf("array algorithm argument count mismatch")
	}
	if isDynamicArray(e.Arguments[0].Type) || e.Op == "array-filter" || arrayBucketOperation(e.Op) {
		return validateDynamicAlgorithmForFunction(function, e)
	}
	n, element, ok := ArrayInfo(e.Arguments[0].Type)
	if !ok || n > 4096 {
		return fmt.Errorf("array algorithm requires a bounded fixed array")
	}
	params, result, ok := FunctionInfo(e.Arguments[1].Type)
	if !ok {
		return fmt.Errorf("array algorithm requires a typed callback")
	}
	captures := len(e.Arguments) - arity
	if len(params) < captures {
		return fmt.Errorf("array callback capture count mismatch")
	}
	for i, captured := range e.Arguments[arity:] {
		if params[i] != captured.Type {
			return fmt.Errorf("array callback capture type mismatch")
		}
	}
	params = params[captures:]
	if e.Op == "array-toSorted" {
		if len(params) != 2 || params[0] != element || params[1] != element || !satisfiesTypeParameterConstraint(function, result, "signedInteger") || e.Type != e.Arguments[0].Type {
			return fmt.Errorf("toSorted requires (element, element) => signed integer and an unchanged result shape")
		}
	} else if e.Op == "array-reduce" || e.Op == "array-reduceRight" {
		if (len(params) != 2 && len(params) != 3) || params[0] != e.Arguments[2].Type || params[1] != element || (len(params) == 3 && params[2] != TypeI64) || result != params[0] || e.Type != result {
			return fmt.Errorf("reduce callback/accumulator mismatch")
		}
	} else {
		if (len(params) != 1 && len(params) != 2) || params[0] != element || (len(params) == 2 && params[1] != TypeI64) {
			return fmt.Errorf("array algorithm callback parameter mismatch")
		}
		if e.Op == "array-map" {
			if result == TypeVoid || e.Type != ArrayType(n, result) {
				return fmt.Errorf("map result shape/type mismatch")
			}
		} else if e.Op == "array-flatMap" {
			flattened, ok := dynamicFlatMapElement(result)
			if !ok || !isDynamicArray(DynamicArrayType(element)) || !scalarLoopValueType(function, element) ||
				!nonnullAlgorithmCallback(e.Arguments[1]) || e.Type != DynamicArrayType(flattened) {
				return fmt.Errorf("owning flatMap on fixed input requires copyable value elements and a proven non-null array callback")
			}
		} else if e.Op == "array-toSortedBy" {
			if !totalOrderValueType(function, result) || e.Type != e.Arguments[0].Type {
				return fmt.Errorf("toSortedBy requires totally ordered scalar/string/native enum keys and an unchanged result shape")
			}
		} else if e.Op == "array-forEach" {
			if result != TypeVoid || e.Type != TypeVoid {
				return fmt.Errorf("forEach requires a void callback and result")
			}
		} else {
			expected := TypeI64
			if isArrayFind(e.Op) {
				if err := validateArrayFindResult(e, element); err != nil {
					return err
				}
				expected = e.Type
			} else if e.Op == "array-every" || e.Op == "array-some" {
				expected = TypeBool
			}
			if result != TypeBool || e.Type != expected {
				return fmt.Errorf("array predicate/result type mismatch")
			}
		}
	}
	if e.Name != "" || e.Operator != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("array algorithm cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPArrayAlgorithm(e Expression, args []string, callbackArity ...int) string {
	if arrayBucketOperation(e.Op) {
		return emitCPPArrayBuckets(e, args, callbackArity...)
	}
	if isDynamicArray(e.Arguments[0].Type) || e.Op == "array-filter" || e.Op == "array-flatMap" {
		return emitCPPDynamicAlgorithm(e, args, callbackArity...)
	}
	if isArrayFind(e.Op) {
		return emitCPPArrayFind(e, args, callbackArity...)
	}
	if e.Op == "array-toSorted" {
		return emitCPPArraySortCompare(e, args)
	}
	if e.Op == "array-toSortedBy" {
		return emitCPPArraySortBy(e, args, callbackArity...)
	}
	var out strings.Builder
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	baseArity := 1
	if e.Op == "array-reduce" || e.Op == "array-reduceRight" {
		baseArity = 2
	}
	argumentArity := baseArity + 1
	captures := len(args) - argumentArity
	callbackArgs := "kir_algo_input[kir_algo_index]"
	if baseArity == 2 {
		callbackArgs = "kir_algo_result, " + callbackArgs
	}
	if parameterCount == captures+baseArity+1 {
		callbackArgs += ", static_cast<std::int64_t>(kir_algo_index)"
	}
	for i := captures - 1; i >= 0; i-- {
		callbackArgs = fmt.Sprintf("kir_algo_capture_%d, %s", i, callbackArgs)
	}
	call := "kir_algo_callback(" + callbackArgs + ")"
	// Materialize the pointer before testing nullness. A const pointer initialized
	// by a dependent capture-free lambda triggers GCC's address-always-nonnull
	// diagnostic on template instantiation, even through this local name.
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_algo_input = %s; auto kir_algo_callback = %s; ", cppType(e.Type), args[0], args[1])
	// Capture construction is part of callback evaluation, before the seed.
	for i, captured := range args[argumentArity:] {
		fmt.Fprintf(&out, "const auto kir_algo_capture_%d = %s; ", i, captured)
	}
	if e.Op == "array-reduce" || e.Op == "array-reduceRight" {
		fmt.Fprintf(&out, "%s kir_algo_result = %s; ", cppType(e.Type), args[2])
	} else if e.Op == "array-map" {
		fmt.Fprintf(&out, "%s kir_algo_result{}; ", cppType(e.Type))
	}
	if e.Op == "array-countIf" {
		out.WriteString("std::int64_t kir_algo_result = 0; ")
	}
	if e.Op == "array-findLastIndex" || e.Op == "array-reduceRight" {
		out.WriteString("for (std::size_t kir_algo_index = kir_algo_input.size(); kir_algo_index > 0;) { --kir_algo_index; ")
	} else {
		out.WriteString("for (std::size_t kir_algo_index = 0; kir_algo_index < kir_algo_input.size(); ++kir_algo_index) { ")
	}
	out.WriteString("if (kir_algo_callback == nullptr) kir_trap(); ")
	switch e.Op {
	case "array-forEach":
		out.WriteString(call + "; ")
	case "array-map":
		out.WriteString("kir_algo_result[kir_algo_index] = " + call + "; ")
	case "array-reduce", "array-reduceRight":
		out.WriteString("kir_algo_result = " + call + "; ")
	case "array-every":
		out.WriteString("if (!" + call + ") return false; ")
	case "array-some":
		out.WriteString("if (" + call + ") return true; ")
	case "array-findIndex", "array-findLastIndex":
		out.WriteString("if (" + call + ") return static_cast<std::int64_t>(kir_algo_index); ")
	case "array-countIf":
		out.WriteString("if (" + call + ") ++kir_algo_result; ")
	}
	out.WriteString("} return ")
	switch e.Op {
	case "array-forEach":
		// A void lambda returns without a value, including on empty input.
	case "array-every":
		out.WriteString("true")
	case "array-some":
		out.WriteString("false")
	case "array-findIndex", "array-findLastIndex":
		out.WriteString("-1")
	default:
		out.WriteString("kir_algo_result")
	}
	out.WriteString("; }())")
	return out.String()
}
