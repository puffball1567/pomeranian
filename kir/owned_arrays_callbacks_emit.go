package kir

import (
	"fmt"
	"strings"
)

// The caller stages the borrowed receiver, callback and independent captures
// once in source order. Callback payloads are values, never element aliases.
func emitCPPOwnedArrayCallback(e Expression, prefix string) string {
	if ownedArrayPredicatePartition(e.Op) {
		return emitCPPOwnedArrayPredicatePartition(e, prefix)
	}
	if ownedArrayMap(e.Op) {
		return emitCPPOwnedArrayMap(e, prefix)
	}
	if ownedArrayQuery(e.Op) {
		return emitCPPOwnedArrayQuery(e, prefix)
	}
	if ownedArraySort(e.Op) {
		return emitCPPOwnedArraySort(e, prefix)
	}
	var out strings.Builder
	out.WriteString(prefix)
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - 2
	callArgs := make([]string, 0, captures+2)
	for i := 0; i < captures; i++ {
		callArgs = append(callArgs, fmt.Sprintf("kir_box_arg%d", i+2))
	}
	callArgs = append(callArgs, "std::move(kir_box_value)")
	if len(params) == captures+2 {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_box_index)")
	}
	call := "kir_box_arg1(" + strings.Join(callArgs, ", ") + ")"
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	out.WriteString("const auto kir_box_size = kir_box_arg0.size(); ")
	if e.Op != "dynamic-box-for-each" {
		out.WriteString("std::size_t kir_box_result = 0; ")
	}
	out.WriteString("for (std::size_t kir_box_index = 0; kir_box_index < kir_box_size; ++kir_box_index) { ")
	fmt.Fprintf(&out, "%s kir_box_value = kir_box_arg0.at(kir_box_index).read(); ", cppType(payload))
	switch e.Op {
	case "dynamic-box-for-each":
		out.WriteString(call + "; ")
	case "dynamic-box-transform":
		out.WriteString("kir_box_arg0.at(kir_box_index).write(" + call + "); ++kir_box_result; ")
	case "dynamic-box-count-if":
		out.WriteString("if (" + call + ") ++kir_box_result; ")
	case "dynamic-box-retain":
		out.WriteString("if (" + call + ") { if (kir_box_result != kir_box_index) kir_box_arg0.at(kir_box_result) = std::move(kir_box_arg0.at(kir_box_index)); ++kir_box_result; } ")
	}
	out.WriteString("} ")
	if e.Op == "dynamic-box-for-each" {
		out.WriteString("return; ")
	} else if e.Op == "dynamic-box-retain" {
		out.WriteString("using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type; kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_box_difference>(kir_box_result), kir_box_arg0.end()); return static_cast<std::int64_t>(kir_box_size - kir_box_result); ")
	} else {
		out.WriteString("return static_cast<std::int64_t>(kir_box_result); ")
	}
	out.WriteString("}())")
	return out.String()
}
