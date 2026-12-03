package kir

import "fmt"

func validateArraySort(e Expression) error {
	return validateArraySortForFunction(Function{}, e)
}

func validateArraySortForFunction(function Function, e Expression) error {
	if err := validateArrayCopy(e); err != nil {
		return err
	}
	_, element, _ := ArrayInfo(e.Type)
	if !totalOrderValueType(function, element) {
		return fmt.Errorf("array sort requires totally ordered integer, boolean, string or native enum elements")
	}
	return nil
}

func emitCPPArraySort(e Expression, args []string) string {
	// Native scalar ordering is total; no user comparator contract is required.
	return "([&]() noexcept -> " + cppType(e.Type) + " { auto kir_sort_result = " + args[0] + "; std::sort(kir_sort_result.begin(), kir_sort_result.end(), [](const auto& left, const auto& right) noexcept { return left < right; }); return kir_sort_result; }())"
}
