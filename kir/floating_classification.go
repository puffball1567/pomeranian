package kir

import "fmt"

var cppFloatingPredicates = map[string]string{
	"finite": "isfinite", "nan": "isnan", "infinite": "isinf", "negative": "signbit",
}

func validateFloatingClassification(e Expression) error {
	return validateFunctionFloatingClassification(Function{}, e)
}

func validateFunctionFloatingClassification(function Function, e Expression) error {
	if cppFloatingPredicates[e.Operator] == "" || e.Type != TypeBool || len(e.TypeArguments) != 0 || len(e.Arguments) != 1 || !satisfiesTypeParameterConstraint(function, e.Arguments[0].Type, "floating") || e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.Fields) != 0 {
		return fmt.Errorf("floating classification requires a known predicate, one float32/float64 argument and a boolean result")
	}
	return nil
}

func emitCPPFloatingClassification(e Expression, argument string) string {
	// The operand appears once. Normal expression sequencing preserves effects;
	// no boxed value, allocation, type coercion or runtime type inspection is used.
	return "std::" + cppFloatingPredicates[e.Operator] + "(" + argument + ")"
}
