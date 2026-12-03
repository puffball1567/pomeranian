package kir

import (
	"fmt"
	"strings"
)

func emitCPPArraySortBy(e Expression, args []string, callbackArity ...int) string {
	n, _, _ := ArrayInfo(e.Type)
	_, key, _ := FunctionInfo(e.Arguments[1].Type)
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_key_input = %s; auto kir_key_callback = %s; ", cppType(e.Type), args[0], args[1])
	var callback []string
	for i, value := range args[2:] {
		name := fmt.Sprintf("kir_key_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, value)
		callback = append(callback, name)
	}
	callback = append(callback, "kir_key_input[kir_key_index]")
	if parameterCount == len(args) {
		callback = append(callback, "static_cast<std::int64_t>(kir_key_index)")
	}
	fmt.Fprintf(&out, "std::array<%s, %d> kir_keys{}; std::array<std::size_t, %d> kir_key_order{}; ", cppType(key), n, n)
	out.WriteString("for (std::size_t kir_key_index = 0; kir_key_index < kir_key_input.size(); ++kir_key_index) { if (kir_key_callback == nullptr) kir_trap(); ")
	out.WriteString("kir_keys[kir_key_index] = kir_key_callback(" + strings.Join(callback, ", ") + "); kir_key_order[kir_key_index] = kir_key_index; } ")
	// Only cached total-order keys enter std::sort, never a user comparator.
	// Original indices break ties, preserving source order for equal keys.
	out.WriteString("std::sort(kir_key_order.begin(), kir_key_order.end(), [&](std::size_t left, std::size_t right) noexcept { if (kir_keys[left] < kir_keys[right]) return true; if (kir_keys[right] < kir_keys[left]) return false; return left < right; }); ")
	out.WriteString("auto kir_key_result = kir_key_input; for (std::size_t kir_key_index = 0; kir_key_index < kir_key_input.size(); ++kir_key_index) { kir_key_result[kir_key_index] = kir_key_input[kir_key_order[kir_key_index]]; } return kir_key_result; }())")
	return out.String()
}
