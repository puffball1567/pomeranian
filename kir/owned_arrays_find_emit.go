package kir

import (
	"fmt"
	"strings"
)

func emitCPPOwnedArrayFind(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto& kir_find_input = %s; auto kir_find_callback = %s; ", cppType(e.Type), args[0], args[1])
	arity := arrayAlgorithmArity(e.Op)
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	var callArgs []string
	// The environment is prepared with the predicate, before an eager fallback.
	for i := arity; i < len(args); i++ {
		name := fmt.Sprintf("kir_find_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, args[i])
		callArgs = append(callArgs, name)
	}
	if ownedArrayFindFallback(e.Op) {
		fmt.Fprintf(&out, "auto kir_find_fallback = %s; ", args[2])
	}
	out.WriteString("const auto kir_find_size = kir_find_input.size(); ")
	if e.Op == "dynamic-box-find-last" || e.Op == "dynamic-box-find-last-or" {
		out.WriteString("for (std::size_t kir_find_cursor = kir_find_size; kir_find_cursor != 0;) { const auto kir_find_index = --kir_find_cursor; ")
	} else {
		out.WriteString("for (std::size_t kir_find_index = 0; kir_find_index < kir_find_size; ++kir_find_index) { ")
	}
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	fmt.Fprintf(&out, "%s kir_find_value = kir_find_input.at(kir_find_index).read(); ", cppType(payload))
	callArgs = append(callArgs, "std::move(kir_find_value)")
	if len(params) == len(args)-arity+2 {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_find_index)")
	}
	fmt.Fprintf(&out, "if (kir_find_callback(%s)) return ", strings.Join(callArgs, ", "))
	// Predicates own their candidate snapshot. Copy only the selected payload
	// again, so strings need no extra retained copy on unsuccessful candidates.
	if ownedArrayFindFallback(e.Op) {
		out.WriteString("kir_find_input.at(kir_find_index).read(); } return kir_find_fallback; ")
	} else {
		fmt.Fprintf(&out, "%s{true, kir_find_input.at(kir_find_index).read()}; } return %s{}; ", cppType(e.Type), cppType(e.Type))
	}
	out.WriteString("}())")
	return out.String()
}
