package kir

import (
	"fmt"
	"strings"
)

// Merge index runs, never passing an arbitrary user comparator to std::sort.
// Every comparison consumes an index, even for contradictory/stateful results.
func emitCPPDynamicSort(e Expression, args []string, callbackArity ...int) string {
	var out strings.Builder
	element, _ := DynamicArrayInfo(e.Arguments[0].Type)
	_, key, _ := FunctionInfo(e.Arguments[1].Type)
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	keys := e.Op == "array-toSortedBy"
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_sort_input = %s; const auto kir_sort_callback = %s; ", cppType(e.Type), args[0], args[1])
	var captures []string
	for i, capture := range args[2:] {
		name := fmt.Sprintf("kir_sort_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		captures = append(captures, name)
	}
	out.WriteString("const auto kir_sort_size = kir_sort_input.size(); std::vector<std::size_t> kir_sort_order(kir_sort_size), kir_sort_work(kir_sort_size); ")
	if keys {
		fmt.Fprintf(&out, "std::vector<%s> kir_sort_keys; kir_sort_keys.reserve(kir_sort_size); ", cppType(key))
	}
	out.WriteString("for (std::size_t kir_sort_index = 0; kir_sort_index < kir_sort_size; ++kir_sort_index) { kir_sort_order[kir_sort_index] = kir_sort_index; ")
	if keys {
		fmt.Fprintf(&out, "const %s kir_sort_value = kir_sort_input[kir_sort_index]; ", cppType(element))
		call := append(append([]string(nil), captures...), "kir_sort_value")
		if parameterCount == len(captures)+2 {
			call = append(call, "static_cast<std::int64_t>(kir_sort_index)")
		}
		fmt.Fprintf(&out, "kir_sort_keys.push_back(kir_sort_callback(%s)); ", strings.Join(call, ", "))
	}
	out.WriteString("} for (std::size_t kir_sort_width = 1; kir_sort_width < kir_sort_size;) { for (std::size_t kir_sort_base = 0; kir_sort_base < kir_sort_size;) { ")
	// Bound additions by the remaining size; doubling width cannot overflow.
	out.WriteString("const auto kir_sort_middle = kir_sort_base + std::min(kir_sort_width, kir_sort_size - kir_sort_base); const auto kir_sort_end = kir_sort_middle + std::min(kir_sort_width, kir_sort_size - kir_sort_middle); auto kir_sort_left = kir_sort_base; auto kir_sort_right = kir_sort_middle; auto kir_sort_output = kir_sort_base; ")
	out.WriteString("while (kir_sort_left < kir_sort_middle && kir_sort_right < kir_sort_end) { ")
	if keys {
		out.WriteString("const bool kir_sort_take_left = !(kir_sort_keys[kir_sort_order[kir_sort_right]] < kir_sort_keys[kir_sort_order[kir_sort_left]]); ")
	} else {
		fmt.Fprintf(&out, "const %s kir_sort_lvalue = kir_sort_input[kir_sort_order[kir_sort_left]]; const %s kir_sort_rvalue = kir_sort_input[kir_sort_order[kir_sort_right]]; ", cppType(element), cppType(element))
		call := append(append([]string(nil), captures...), "kir_sort_lvalue", "kir_sort_rvalue")
		fmt.Fprintf(&out, "const bool kir_sort_take_left = kir_sort_callback(%s) <= 0; ", strings.Join(call, ", "))
	}
	out.WriteString("if (kir_sort_take_left) kir_sort_work[kir_sort_output++] = kir_sort_order[kir_sort_left++]; else kir_sort_work[kir_sort_output++] = kir_sort_order[kir_sort_right++]; } ")
	out.WriteString("while (kir_sort_left < kir_sort_middle) kir_sort_work[kir_sort_output++] = kir_sort_order[kir_sort_left++]; while (kir_sort_right < kir_sort_end) kir_sort_work[kir_sort_output++] = kir_sort_order[kir_sort_right++]; kir_sort_base = kir_sort_end; } kir_sort_order.swap(kir_sort_work); if (kir_sort_width >= kir_sort_size - kir_sort_width) break; kir_sort_width += kir_sort_width; } ")
	fmt.Fprintf(&out, "%s kir_sort_result; kir_sort_result.reserve(kir_sort_size); for (const auto kir_sort_index : kir_sort_order) kir_sort_result.push_back(kir_sort_input[kir_sort_index]); return kir_sort_result; }())", cppType(e.Type))
	return out.String()
}
