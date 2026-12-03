package kir

import "fmt"

func validateArrayValueSearch(e Expression) error {
	if (len(e.Arguments) != 2 && len(e.Arguments) != 3) || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array value search requires two operands, an optional int64 start and no unrelated metadata")
	}
	if len(e.Arguments) == 3 && e.Arguments[2].Type != TypeI64 {
		return fmt.Errorf("array value search start must be int64")
	}
	n, element, ok := ArrayInfo(e.Arguments[0].Type)
	want := TypeI64
	if e.Op == "array-includes-value" {
		want = TypeBool
	}
	if !ok || n > 4096 || (!comparableValueType(element) && element != TypeString) || e.Arguments[1].Type != element || e.Type != want {
		return fmt.Errorf("array value search requires bounded comparable elements and matching result")
	}
	return nil
}

func emitCPPArrayValueSearch(e Expression, args []string) string {
	prefix := "([&]() noexcept -> " + cppType(e.Type) + " { const auto kir_search_values = " + args[0] + "; const auto kir_search_needle = " + args[1] + "; "
	start := "0"
	if e.Op == "array-last-index-of" {
		start = "static_cast<std::int64_t>(kir_search_values.size()) - 1"
	}
	if len(args) == 3 {
		start = args[2]
	}
	prefix += "const std::int64_t kir_search_start = " + start + "; const auto kir_search_size = static_cast<std::int64_t>(kir_search_values.size()); "
	// Compare before adding: neither INT64_MIN negation nor INT64_MAX + 1
	// is required to normalize a bounded search range.
	bound := "kir_search_start < 0 ? (kir_search_start < -kir_search_size ? 0 : kir_search_size + kir_search_start) : (kir_search_start >= kir_search_size ? kir_search_size : kir_search_start)"
	loop := "for (std::size_t kir_search_i = kir_search_bound; kir_search_i < kir_search_values.size(); ++kir_search_i) { "
	if e.Op == "array-last-index-of" {
		bound = "kir_search_start < 0 ? (kir_search_start < -kir_search_size ? 0 : kir_search_size + kir_search_start + 1) : (kir_search_start >= kir_search_size ? kir_search_size : kir_search_start + 1)"
		// Empty arrays have no inclusive last position.
		bound = "kir_search_size == 0 ? 0 : (" + bound + ")"
		loop = "for (std::size_t kir_search_left = kir_search_bound; kir_search_left > 0; --kir_search_left) { const auto kir_search_i = kir_search_left - 1; "
	}
	prefix += "const auto kir_search_bound = static_cast<std::size_t>(" + bound + "); "
	match, missing := "static_cast<std::int64_t>(kir_search_i)", "-1"
	if e.Op == "array-includes-value" {
		match, missing = "true", "false"
	}
	return prefix + loop + "if (kir_search_values[kir_search_i] == kir_search_needle) return " + match + "; } return " + missing + "; }())"
}
