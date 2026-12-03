package kir

import (
	"fmt"
	"strings"
)

func emitCPPOwnedArrayMap(e Expression, prefix string) string {
	var out strings.Builder
	out.WriteString(prefix)
	params, result, _ := FunctionInfo(e.Arguments[1].Type)
	callArgs := make([]string, 0, len(params))
	for i := 2; i < len(e.Arguments); i++ {
		callArgs = append(callArgs, fmt.Sprintf("kir_box_arg%d", i))
	}
	callArgs = append(callArgs, "std::move(kir_map_value)")
	if len(params) == len(e.Arguments) {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_map_index)")
	}
	fmt.Fprintf(&out, "%s kir_map_result; const auto kir_map_size = kir_box_arg0.size(); ", cppType(e.Type))
	if e.Op == "dynamic-box-map" {
		out.WriteString("kir_map_result.reserve(kir_map_size); ")
	} else if n, _, fixed := ArrayInfo(result); fixed && n > 0 {
		// Guard multiplication before reserving a fixed-chunk output. Dynamic
		// chunks retain one-pass callback evaluation and ordinary vector growth.
		fmt.Fprintf(&out, "if (kir_map_size <= kir_map_result.max_size() / %d) kir_map_result.reserve(kir_map_size * %d); ", n, n)
	}
	out.WriteString("for (std::size_t kir_map_index = 0; kir_map_index < kir_map_size; ++kir_map_index) { ")
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	fmt.Fprintf(&out, "%s kir_map_value = kir_box_arg0.at(kir_map_index).read(); ", cppType(payload))
	call := "kir_box_arg1(" + strings.Join(callArgs, ", ") + ")"
	if e.Op == "dynamic-box-map" {
		out.WriteString("kir_map_result.push_back(" + call + "); ")
	} else {
		emitCPPFlatMapChunk(&out, "kir_map", call, result == e.Type)
	}
	out.WriteString("} return kir_map_result; }())")
	return out.String()
}
