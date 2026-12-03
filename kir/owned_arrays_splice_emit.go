package kir

import (
	"fmt"
	"strings"
)

func emitCPPOwnedArraySplice(e Expression, prefix string) string {
	var out strings.Builder
	out.WriteString(prefix)
	out.WriteString(`const auto kir_splice_size = kir_box_arg0.size();
const auto kir_splice_first = kir_dynamic_offset(kir_splice_size, kir_box_arg1);
const auto kir_splice_available = kir_splice_size - kir_splice_first;
`)
	count := "kir_splice_available"
	// A positive int64 count is compared in uint64 before narrowing to size_t.
	// This also preserves clipping on an ILP32 target.
	if len(e.Arguments) > 2 {
		count = "kir_box_arg2 <= 0 ? std::size_t{0} : static_cast<std::size_t>(std::min(static_cast<std::uint64_t>(kir_splice_available), static_cast<std::uint64_t>(kir_box_arg2)))"
	}
	incoming := len(e.Arguments) - 3
	if incoming < 0 {
		incoming = 0
	}
	fmt.Fprintf(&out, "const auto kir_splice_count = %s; const auto kir_splice_retained = kir_splice_size - kir_splice_count; ", count)
	if incoming > 0 {
		fmt.Fprintf(&out, "if (std::size_t{%d} > kir_box_arg0.max_size() - kir_splice_retained) return {false, {}}; ", incoming)
	}
	fmt.Fprintf(&out, "%s kir_splice_removed; kir_splice_removed.reserve(kir_splice_count); kir_box_arg0.reserve(kir_splice_retained + std::size_t{%d}); ", cppType(e.Arguments[0].Type), incoming)
	out.WriteString(`using kir_splice_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type;
if (kir_splice_count != 0) {
 for (std::size_t kir_splice_index = 0; kir_splice_index < kir_splice_count; ++kir_splice_index)
  kir_splice_removed.push_back(std::move(kir_box_arg0.at(kir_splice_first + kir_splice_index)));
 kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_splice_difference>(kir_splice_first),
  kir_box_arg0.begin() + static_cast<kir_splice_difference>(kir_splice_first + kir_splice_count));
}
`)
	for i := 3; i < len(e.Arguments); i++ {
		fmt.Fprintf(&out, "kir_box_arg0.push_back(std::move(kir_box_arg%d)); ", i)
	}
	if incoming > 0 {
		out.WriteString(`if (kir_splice_first != kir_splice_retained)
 std::rotate(kir_box_arg0.begin() + static_cast<kir_splice_difference>(kir_splice_first),
  kir_box_arg0.begin() + static_cast<kir_splice_difference>(kir_splice_retained), kir_box_arg0.end());
`)
	}
	out.WriteString("return {true, std::move(kir_splice_removed)}; }())")
	return out.String()
}
