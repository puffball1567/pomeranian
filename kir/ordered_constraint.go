package kir

import "strings"

func orderedComparisonOperator(operator string) bool {
	switch operator {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	default:
		return false
	}
}

func cppOrderedConstraint(module Module) string {
	code := strings.TrimSuffix(cppOrderedConstraintPrelude, ";\n")
	// Admit only native identities present in the checked module. Their scoped
	// representation and built-in comparison guards still run independently.
	for _, typ := range nativeEnumTypes(module) {
		_, symbol, _, _ := NativeEnumInfo(typ)
		code += " || std::is_same_v<T, " + symbol + ">"
	}
	return code + ";\n"
}

// This is an operator capability, not a total-order claim: floating NaNs keep
// IEEE unordered comparisons. Restrict native instantiation to the source set.
const cppOrderedConstraintPrelude = `
#include <string>
template <typename T> concept kir_ordered =
    kir_integer<T> || kir_floating<T> || std::is_same_v<T, std::string>;
`
