package kir

import (
	"fmt"
	"strings"
)

// User comparators need not satisfy a native sorting algorithm's strict weak
// ordering precondition. Merge bounded index runs instead: each comparison
// consumes one index even for contradictory or stateful callbacks.
func emitCPPArraySortCompare(e Expression, args []string) string {
	n, _, _ := ArrayInfo(e.Type)
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_sort_input = %s; auto kir_sort_callback = %s; ", cppType(e.Type), args[0], args[1])
	var callback []string
	for i, value := range args[2:] {
		name := fmt.Sprintf("kir_sort_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, value)
		callback = append(callback, name)
	}
	callback = append(callback, "kir_sort_input[kir_sort_order[kir_sort_left]]", "kir_sort_input[kir_sort_order[kir_sort_right]]")
	fmt.Fprintf(&out, "std::array<std::size_t, %d> kir_sort_order{}, kir_sort_work{}; ", n)
	out.WriteString("for (std::size_t i = 0; i < kir_sort_order.size(); ++i) kir_sort_order[i] = i; ")
	out.WriteString("for (std::size_t width = 1; width < kir_sort_order.size(); width *= 2) { ")
	out.WriteString("for (std::size_t base = 0; base < kir_sort_order.size(); base += 2 * width) { ")
	out.WriteString("const auto middle = std::min(base + width, kir_sort_order.size()); const auto end = std::min(base + 2 * width, kir_sort_order.size()); ")
	out.WriteString("auto kir_sort_left = base; auto kir_sort_right = middle; auto output = base; ")
	out.WriteString("while (kir_sort_left < middle && kir_sort_right < end) { if (kir_sort_callback == nullptr) kir_trap(); ")
	out.WriteString("if (kir_sort_callback(" + strings.Join(callback, ", ") + ") <= 0) kir_sort_work[output++] = kir_sort_order[kir_sort_left++]; else kir_sort_work[output++] = kir_sort_order[kir_sort_right++]; } ")
	out.WriteString("while (kir_sort_left < middle) kir_sort_work[output++] = kir_sort_order[kir_sort_left++]; ")
	out.WriteString("while (kir_sort_right < end) kir_sort_work[output++] = kir_sort_order[kir_sort_right++]; } kir_sort_order = kir_sort_work; } ")
	out.WriteString("auto kir_sort_result = kir_sort_input; for (std::size_t i = 0; i < kir_sort_order.size(); ++i) kir_sort_result[i] = kir_sort_input[kir_sort_order[i]]; return kir_sort_result; }())")
	return out.String()
}
