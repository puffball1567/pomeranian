package kir

import "fmt"

// Default ordering requires a total order, including integer-constrained parameters.
// Floating-point callers must supply a comparator or a total-order key.
func validateDynamicDefaultSort(e Expression, element Type) error {
	return validateDynamicDefaultSortForFunction(Function{}, e, element)
}

func validateDynamicDefaultSortForFunction(function Function, e Expression, element Type) error {
	if len(e.Arguments) != 1 || e.Type != e.Arguments[0].Type || !totalOrderValueType(function, element) {
		return fmt.Errorf("default dynamic sort requires one Array of totally ordered integers, booleans, strings or native enums and a matching result")
	}
	return nil
}

func emitCPPDynamicDefaultSortBody(e Expression) string {
	element, _ := DynamicArrayInfo(e.Type)
	// The input binding may borrow a read-only value; mutate only the new copy.
	return "auto kir_sort_result = kir_dynamic_arg0; std::sort(kir_sort_result.begin(), kir_sort_result.end(), [](const " + cppType(element) + "& left, const " + cppType(element) + "& right) noexcept { return left < right; }); return kir_sort_result; "
}
