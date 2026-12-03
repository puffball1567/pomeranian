package kir

import "fmt"

// All index operands have already been staged in source order. Iterator
// arithmetic and access occur only inside the successfully checked branch.
func emitCPPOwnedArrayLayout(e Expression, prefix string) string {
	if e.Op == "dynamic-box-clear" {
		return prefix + "const auto kir_box_count = static_cast<std::int64_t>(kir_box_arg0.size()); kir_box_arg0.clear(); return kir_box_count; }())"
	}
	if e.Op == "dynamic-box-truncate" {
		return prefix + "const bool kir_box_ok = [](auto count, std::size_t size) noexcept { if constexpr (std::is_signed_v<decltype(count)>) { if (count < 0) return false; } return static_cast<std::uint64_t>(count) <= size; }(kir_box_arg1, kir_box_arg0.size()); if (kir_box_ok) { using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type; kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_box_difference>(kir_box_arg1), kir_box_arg0.end()); } return kir_box_ok; }())"
	}
	body := "std::swap(kir_box_arg0.at(kir_box_from), kir_box_arg0.at(kir_box_to));"
	if e.Op == "dynamic-box-move" {
		body = "using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type; const auto kir_box_begin = kir_box_arg0.begin(); if (kir_box_from < kir_box_to) std::rotate(kir_box_begin + static_cast<kir_box_difference>(kir_box_from), kir_box_begin + static_cast<kir_box_difference>(kir_box_from + 1), kir_box_begin + static_cast<kir_box_difference>(kir_box_to + 1)); else if (kir_box_to < kir_box_from) std::rotate(kir_box_begin + static_cast<kir_box_difference>(kir_box_to), kir_box_begin + static_cast<kir_box_difference>(kir_box_from), kir_box_begin + static_cast<kir_box_difference>(kir_box_from + 1));"
	}
	return prefix + fmt.Sprintf("const bool kir_box_ok = kir_dynamic_in_range(kir_box_arg0, kir_box_arg1) && kir_dynamic_in_range(kir_box_arg0, kir_box_arg2); if (kir_box_ok) { const auto kir_box_from = static_cast<std::size_t>(kir_box_arg1); const auto kir_box_to = static_cast<std::size_t>(kir_box_arg2); %s } return kir_box_ok; }())", body)
}
