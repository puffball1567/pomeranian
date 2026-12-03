package kir

import "fmt"

func ownedArrayComparison(op string) bool {
	return op == "dynamic-box-equal" || op == "dynamic-box-starts-with" || op == "dynamic-box-ends-with"
}

func validateOwnedArrayComparison(e Expression) error {
	if len(e.Arguments) != 2 || e.Type != TypeBool || !isOwnedArray(e.Arguments[0].Type) || e.Arguments[0].Type != e.Arguments[1].Type {
		return fmt.Errorf("array Box comparison requires matching owning arrays and boolean result")
	}
	return nil
}

// Both inputs are read-only borrowed. Equality is payload equality, including
// IEEE NaN behavior, so even an array compared with itself must inspect values.
func emitCPPOwnedArrayComparison(e Expression, prefix string) string {
	code := prefix + "const auto kir_compare_left_size = kir_box_arg0.size(); const auto kir_compare_right_size = kir_box_arg1.size(); "
	if e.Op == "dynamic-box-equal" {
		code += "if (kir_compare_left_size != kir_compare_right_size) return false; "
	} else {
		code += "if (kir_compare_right_size > kir_compare_left_size) return false; "
	}
	offset := "std::size_t{0}"
	if e.Op == "dynamic-box-ends-with" {
		offset = "kir_compare_left_size - kir_compare_right_size"
	}
	return code + "const auto kir_compare_offset = " + offset + "; for (std::size_t kir_compare_index = 0; kir_compare_index < kir_compare_right_size; ++kir_compare_index) { if (!kir_box_arg0.at(kir_compare_offset + kir_compare_index).payload_equal(kir_box_arg1.at(kir_compare_index))) return false; } return true; }())"
}
