package kir

import "fmt"

func validateFunctionNumericConversion(function Function, expression Expression) error {
	if len(expression.Arguments) != 1 || Type(expression.Target) != expression.Type {
		return fmt.Errorf("conversion to %s is invalid", expression.Type)
	}
	if expression.Name != "" || expression.Value != "" || expression.Operator != "" || expression.Intrinsic != "" || len(expression.Fields) != 0 || len(expression.TypeArguments) != 0 {
		return fmt.Errorf("numeric conversion cannot carry unrelated metadata")
	}
	target, source := expression.Type, expression.Arguments[0].Type
	concrete := isRuntimeType(target) && convertible(target, source)
	integer := satisfiesIntegerConstraint(function, target, "integer") && satisfiesIntegerConstraint(function, source, "integer")
	floating := satisfiesTypeParameterConstraint(function, target, "floating") && satisfiesTypeParameterConstraint(function, source, "number")
	common := typeParameterConstraint(function, target) == "number" && (satisfiesIntegerConstraint(function, source, "integer") || target == source)
	if !concrete && !integer && !floating && !common {
		return fmt.Errorf("conversion to %s lacks sufficient numeric source/target constraints", target)
	}
	return nil
}
