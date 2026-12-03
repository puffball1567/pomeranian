package kir

import (
	"fmt"
	"strings"
)

func emitCPPOwnedArrayQuery(e Expression, prefix string) string {
	var out strings.Builder
	out.WriteString(prefix)
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	args := make([]string, 0, len(params))
	for i := 2; i < len(e.Arguments); i++ {
		args = append(args, fmt.Sprintf("kir_box_arg%d", i))
	}
	args = append(args, "std::move(kir_query_value)")
	if len(params) == len(e.Arguments) {
		args = append(args, "static_cast<std::int64_t>(kir_query_index)")
	}
	out.WriteString("const auto kir_query_size = kir_box_arg0.size(); ")
	if e.Op == "dynamic-box-find-last-index" {
		// Decrement only after proving the cursor is nonzero; no signed or
		// unsigned underflow is needed to visit the final element or empty input.
		out.WriteString("for (std::size_t kir_query_cursor = kir_query_size; kir_query_cursor != 0;) { const auto kir_query_index = --kir_query_cursor; ")
	} else {
		out.WriteString("for (std::size_t kir_query_index = 0; kir_query_index < kir_query_size; ++kir_query_index) { ")
	}
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	fmt.Fprintf(&out, "%s kir_query_value = kir_box_arg0.at(kir_query_index).read(); const bool kir_query_match = kir_box_arg1(%s); ", cppType(payload), strings.Join(args, ", "))
	switch e.Op {
	case "dynamic-box-some":
		out.WriteString("if (kir_query_match) return true; } return false; ")
	case "dynamic-box-every":
		out.WriteString("if (!kir_query_match) return false; } return true; ")
	default:
		out.WriteString("if (kir_query_match) return static_cast<std::int64_t>(kir_query_index); } return std::int64_t{-1}; ")
	}
	out.WriteString("}())")
	return out.String()
}
