package kir

import (
	"fmt"
	"strings"
)

func emitCPPOwnedArrayFold(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto& kir_fold_input = %s; auto kir_fold_callback = %s; ", cppType(e.Type), args[0], args[1])
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	callArgs := make([]string, 0, len(params))
	// Capture snapshots belong to callback evaluation, before the eager seed.
	for i := 3; i < len(args); i++ {
		name := fmt.Sprintf("kir_fold_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, args[i])
		callArgs = append(callArgs, name)
	}
	fmt.Fprintf(&out, "%s kir_fold_result = %s; const auto kir_fold_size = kir_fold_input.size(); ", cppType(e.Type), args[2])
	callArgs = append(callArgs, "std::move(kir_fold_result)", "std::move(kir_fold_value)")
	if len(params) == len(args) {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_fold_index)")
	}
	if e.Op == "dynamic-box-reduce-right" {
		out.WriteString("for (std::size_t kir_fold_cursor = kir_fold_size; kir_fold_cursor != 0;) { const auto kir_fold_index = --kir_fold_cursor; ")
	} else {
		out.WriteString("for (std::size_t kir_fold_index = 0; kir_fold_index < kir_fold_size; ++kir_fold_index) { ")
	}
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	fmt.Fprintf(&out, "%s kir_fold_value = kir_fold_input.at(kir_fold_index).read(); kir_fold_result = kir_fold_callback(%s); } return kir_fold_result; }())", cppType(payload), strings.Join(callArgs, ", "))
	return out.String()
}
