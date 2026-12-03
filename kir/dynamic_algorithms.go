package kir

import "fmt"

func dynamicAlgorithmOperation(op string) bool {
	switch op {
	case "array-map", "array-reduce", "array-reduceRight", "array-every", "array-some", "array-findIndex", "array-findLastIndex", "array-countIf", "array-forEach":
		return true
	case "array-filter", "array-partition", "array-groupBy", "array-distinctBy", "array-find", "array-findLast", "array-findOr", "array-findLastOr":
		return true
	case "array-toSorted", "array-toSortedBy":
		return true
	case "array-flatMap":
		return true
	}
	return false
}

// Non-nullness is structural, not an assumption based on a callable's type.
// Variables and arbitrary call results may be null; a proven fallback admits
// them without introducing an algorithm-specific runtime crash path.
func nonnullAlgorithmCallback(e Expression) bool {
	switch e.Op {
	case "function-ref":
		return true
	case "select":
		return len(e.Arguments) == 3 && nonnullAlgorithmCallback(e.Arguments[1]) && nonnullAlgorithmCallback(e.Arguments[2])
	case "function-coalesce":
		return len(e.Arguments) == 2 && (nonnullAlgorithmCallback(e.Arguments[0]) || nonnullAlgorithmCallback(e.Arguments[1]))
	}
	return false
}

func validateDynamicAlgorithm(e Expression) error {
	return validateDynamicAlgorithmForFunction(Function{}, e)
}

func validateDynamicAlgorithmForFunction(function Function, e Expression) error {
	arity := arrayAlgorithmArity(e.Op)
	if !dynamicAlgorithmOperation(e.Op) || len(e.Arguments) < arity || e.Name != "" || e.Target != "" || e.Operator != "" || e.Value != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("dynamic algorithm requires supported operands without unrelated metadata")
	}
	element, ok := DynamicArrayInfo(e.Arguments[0].Type)
	if !ok {
		element, ok = fixedArraySelectionElement(function, e)
	}
	if !ok || !nonnullAlgorithmCallback(e.Arguments[1]) {
		return fmt.Errorf("owning algorithm requires an Array (or supported fixed input) and a proven non-null callback")
	}
	params, result, ok := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - arity
	if !ok || len(params) < captures {
		return fmt.Errorf("dynamic algorithm requires a typed callback and matching captures")
	}
	for i, capture := range e.Arguments[arity:] {
		if params[i] != capture.Type || !scalarLoopValueType(function, capture.Type) {
			return fmt.Errorf("dynamic callback capture type mismatch")
		}
	}
	params = params[captures:]
	if e.Op == "array-toSorted" {
		if len(params) != 2 || params[0] != element || params[1] != element || !satisfiesTypeParameterConstraint(function, result, "signedInteger") || e.Type != e.Arguments[0].Type {
			return fmt.Errorf("dynamic toSorted requires (element, element) => signed integer and unchanged Array type")
		}
		return nil
	}
	if e.Op == "array-reduce" || e.Op == "array-reduceRight" {
		if (len(params) != 2 && len(params) != 3) || params[0] != e.Arguments[2].Type || params[1] != element || len(params) == 3 && params[2] != TypeI64 || result != params[0] || e.Type != result || !scalarLoopValueType(function, result) {
			return fmt.Errorf("dynamic reduce callback/accumulator mismatch")
		}
		return nil
	}
	if (len(params) != 1 && len(params) != 2) || params[0] != element || len(params) == 2 && params[1] != TypeI64 {
		return fmt.Errorf("dynamic callback parameter mismatch")
	}
	switch e.Op {
	case "array-flatMap":
		flattened, ok := dynamicFlatMapElement(result)
		if !ok || !isDynamicArray(e.Type) || e.Type != DynamicArrayType(flattened) {
			return fmt.Errorf("dynamic flatMap requires a fixed/dynamic array callback result with supported value elements")
		}
	case "array-toSortedBy":
		if !totalOrderValueType(function, result) || e.Type != e.Arguments[0].Type {
			return fmt.Errorf("dynamic toSortedBy requires totally ordered integer/boolean/string/native enum keys and unchanged Array type")
		}
	case "array-map":
		if !isDynamicArray(e.Type) || e.Type != DynamicArrayType(result) {
			return fmt.Errorf("dynamic map requires a supported Array result element")
		}
	case "array-forEach":
		if result != TypeVoid || e.Type != TypeVoid {
			return fmt.Errorf("dynamic forEach requires a void callback/result")
		}
	case "array-filter":
		if result != TypeBool || e.Type != DynamicArrayType(element) {
			return fmt.Errorf("filter requires a boolean predicate and Array of its input element type")
		}
	case "array-partition", "array-groupBy", "array-distinctBy":
		return validateArrayBucketResult(function, e, element, result)
	default:
		if isArrayFind(e.Op) {
			if result != TypeBool {
				return fmt.Errorf("dynamic find predicate must return boolean")
			}
			return validateArrayFindResult(e, element)
		}
		want := TypeI64
		if e.Op == "array-every" || e.Op == "array-some" {
			want = TypeBool
		}
		if result != TypeBool || e.Type != want {
			return fmt.Errorf("dynamic predicate/result mismatch")
		}
	}
	return nil
}
