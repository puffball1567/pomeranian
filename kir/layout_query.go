package kir

import (
	"fmt"
	"strings"
)

// Layout queries describe generated C++ value representations, not C ABI
// compatibility, serialized size, pointee storage or an allocation budget.
func layoutValueType(t Type) bool {
	return functionLayoutValueType(Function{}, t)
}

func functionLayoutValueType(function Function, t Type) bool {
	if isNativeEnum(t) || isNativeUnion(t) || isNativeStruct(t) || t == TypeBool || satisfiesTypeParameterConstraint(function, t, "number") {
		return true
	}
	if _, element, ok := ArrayInfo(t); ok {
		return functionLayoutValueType(function, element)
	}
	if fields, ok := RecordInfo(t); ok {
		for _, f := range fields {
			if !functionLayoutValueType(function, f.Type) {
				return false
			}
		}
		return true
	}
	return false
}

func validateLayoutQuery(e Expression) error {
	return validateFunctionLayoutQuery(Function{}, e)
}

func validateFunctionLayoutQuery(function Function, e Expression) error {
	if e.Type != TypeI64 || len(e.Arguments) != 0 || len(e.TypeArguments) != 1 || !functionLayoutValueType(function, e.TypeArguments[0]) {
		return fmt.Errorf("layout query requires one proven numeric/boolean value type and an int64 result")
	}
	if (e.Op != "layout-offset" && e.Name != "") || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 {
		return fmt.Errorf("layout query carries unrelated metadata")
	}
	if e.Op == "layout-offset" {
		_, err := layoutOffsetTerms(e.TypeArguments[0], e.Name)
		return err
	}
	return nil
}

func emitCPPLayoutQuery(e Expression) string {
	if e.Op == "layout-offset" {
		terms, _ := layoutOffsetTerms(e.TypeArguments[0], e.Name)
		offsets := make([]string, 0, len(terms))
		for _, term := range terms {
			offsets = append(offsets, emitCPPLayoutOffsetTerm(term))
		}
		return "static_cast<std::int64_t>(" + strings.Join(offsets, " + ") + ")"
	}
	operation := "sizeof"
	if e.Op == "layout-align" {
		operation = "alignof"
	}
	return "static_cast<std::int64_t>(" + operation + "(" + cppType(e.TypeArguments[0]) + "))"
}
