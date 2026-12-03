package kir

import (
	"fmt"
	"strings"
)

// Selection keeps input and captures independent. A fallback is an eager
// argument, even when a match is found. No-match is an ordinary value result.
func emitCPPDynamicSelection(e Expression, args []string, callbackArity ...int) string {
	var out strings.Builder
	arity := arrayAlgorithmArity(e.Op)
	captures := len(args) - arity
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	element, dynamic := DynamicArrayInfo(e.Arguments[0].Type)
	if !dynamic {
		_, element, _ = ArrayInfo(e.Arguments[0].Type)
	}
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_select_input = %s; const auto kir_select_callback = %s; ", cppType(e.Type), args[0], args[1])
	var callArgs []string
	for i, capture := range args[arity:] {
		name := fmt.Sprintf("kir_select_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		callArgs = append(callArgs, name)
	}
	if arity == 3 {
		fmt.Fprintf(&out, "%s kir_select_fallback = %s; ", cppType(element), args[2])
	}
	if e.Op == "array-filter" {
		// Grow only for matches; a no-match output needs no vector allocation.
		fmt.Fprintf(&out, "%s kir_select_result{}; ", cppType(e.Type))
	}
	callArgs = append(callArgs, "kir_select_value")
	indexed := parameterCount == captures+2
	if indexed {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_select_index)")
	}
	// Traverse the private snapshot with const iterators. Materializing a typed
	// value also keeps vector<bool> proxies out of callbacks and returned values.
	if e.Op == "array-findLast" || e.Op == "array-findLastOr" {
		if indexed {
			out.WriteString("std::size_t kir_select_index = kir_select_input.size(); ")
		}
		out.WriteString("for (auto kir_select_item = kir_select_input.crbegin(); kir_select_item != kir_select_input.crend(); ++kir_select_item) { ")
		if indexed {
			out.WriteString("--kir_select_index; ")
		}
	} else {
		if indexed {
			out.WriteString("std::size_t kir_select_index = 0; ")
		}
		out.WriteString("for (auto kir_select_item = kir_select_input.cbegin(); kir_select_item != kir_select_input.cend(); ++kir_select_item")
		if indexed {
			out.WriteString(", ++kir_select_index")
		}
		out.WriteString(") { ")
	}
	fmt.Fprintf(&out, "const %s kir_select_value = *kir_select_item; if (kir_select_callback(%s)) ", cppType(element), strings.Join(callArgs, ", "))

	switch {
	case e.Op == "array-filter":
		out.WriteString("kir_select_result.push_back(kir_select_value); } return kir_select_result; ")
	case arity == 3:
		out.WriteString("return kir_select_value; } return kir_select_fallback; ")
	default:
		fmt.Fprintf(&out, "return %s{true, kir_select_value}; } return %s{}; ", cppType(e.Type), cppType(e.Type))
	}
	out.WriteString("}())")
	return out.String()
}
