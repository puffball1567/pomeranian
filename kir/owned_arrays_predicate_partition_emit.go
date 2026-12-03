package kir

import (
	"fmt"
	"strings"
)

func emitCPPOwnedArrayPredicatePartition(e Expression, prefix string) string {
	var out strings.Builder
	out.WriteString(prefix)
	extract := e.Op == "dynamic-box-extract-if"
	if extract {
		fmt.Fprintf(&out, "%s kir_partition_out; ", cppType(e.Type))
	}
	out.WriteString("const auto kir_partition_size = kir_box_arg0.size(); std::size_t kir_partition_kept = 0; ")
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - 2
	args := make([]string, 0, captures+2)
	for i := 0; i < captures; i++ {
		args = append(args, fmt.Sprintf("kir_box_arg%d", i+2))
	}
	args = append(args, "std::move(kir_partition_value)")
	if len(params) == captures+2 {
		args = append(args, "static_cast<std::int64_t>(kir_partition_index)")
	}
	payload, _ := ownedArrayPayload(e.Arguments[0].Type)
	fmt.Fprintf(&out, "for (std::size_t kir_partition_index = 0; kir_partition_index < kir_partition_size; ++kir_partition_index) { %s kir_partition_value = kir_box_arg0.at(kir_partition_index).read(); ", cppType(payload))
	fmt.Fprintf(&out, "if (kir_box_arg1(%s)) { ", strings.Join(args, ", "))
	if extract {
		// Reserve the remaining upper bound only on the first selected owner;
		// predicates run once and an all-false selection allocates nothing.
		out.WriteString("if (kir_partition_out.empty()) kir_partition_out.reserve(kir_partition_size - kir_partition_index); kir_partition_out.push_back(std::move(kir_box_arg0.at(kir_partition_index))); ")
	}
	out.WriteString("} else { if (kir_partition_kept != kir_partition_index) kir_box_arg0.at(kir_partition_kept) = std::move(kir_box_arg0.at(kir_partition_index)); ++kir_partition_kept; } } ")
	out.WriteString(`if (kir_partition_kept != kir_partition_size) {
 using kir_partition_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type;
 kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_partition_difference>(kir_partition_kept), kir_box_arg0.end());
} `)
	if extract {
		out.WriteString("return kir_partition_out; }())")
	} else {
		out.WriteString("return static_cast<std::int64_t>(kir_partition_size - kir_partition_kept); }())")
	}
	return out.String()
}
