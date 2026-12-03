package kir

import (
	"fmt"
	"strings"
)

func validateDynamicSplice(e Expression, element Type) error {
	if len(e.Arguments) < 3 || len(e.Arguments) > 67 || e.Type != e.Arguments[0].Type || e.Arguments[1].Type != TypeI64 || e.Arguments[2].Type != TypeI64 {
		return fmt.Errorf("dynamic toSpliced requires an Array result, int64 start/delete count and at most 64 inserted values")
	}
	for _, item := range e.Arguments[3:] {
		if item.Type != element {
			return fmt.Errorf("dynamic toSpliced inserted value type mismatch")
		}
	}
	return nil
}

func emitCPPDynamicSpliceBody(e Expression) string {
	var b strings.Builder
	b.WriteString("const auto kir_splice_first = kir_dynamic_offset(kir_dynamic_arg0.size(), kir_dynamic_arg1); ")
	b.WriteString("const auto kir_splice_available = kir_dynamic_arg0.size() - kir_splice_first; ")
	b.WriteString("const auto kir_splice_removed = kir_dynamic_arg2 <= 0 ? std::size_t{0} : static_cast<std::size_t>(std::min<std::uint64_t>(static_cast<std::uint64_t>(kir_dynamic_arg2), kir_splice_available)); ")
	fmt.Fprintf(&b, "%s kir_splice_out{}; ", cppType(e.Type))
	b.WriteString("const auto kir_splice_retained = kir_dynamic_arg0.size() - kir_splice_removed; ")
	// Avoid overflowing the reservation size. If the final length exceeds the
	// native container's limit, its ordinary checked growth handles failure.
	fmt.Fprintf(&b, "if (std::size_t{%d} <= kir_splice_out.max_size() - kir_splice_retained) kir_splice_out.reserve(kir_splice_retained + std::size_t{%d}); ", len(e.Arguments)-3, len(e.Arguments)-3)
	// The staged receiver can be a reference; remove cv/ref before naming its
	// iterator difference type rather than exposing any source storage alias.
	b.WriteString("using kir_splice_difference = typename std::remove_cvref_t<decltype(kir_dynamic_arg0)>::difference_type; ")
	b.WriteString("const auto kir_splice_begin = kir_dynamic_arg0.begin(); kir_splice_out.insert(kir_splice_out.end(), kir_splice_begin, kir_splice_begin + static_cast<kir_splice_difference>(kir_splice_first)); ")
	for i := 3; i < len(e.Arguments); i++ {
		fmt.Fprintf(&b, "kir_splice_out.push_back(std::move(kir_dynamic_arg%d)); ", i)
	}
	b.WriteString("kir_splice_out.insert(kir_splice_out.end(), kir_splice_begin + static_cast<kir_splice_difference>(kir_splice_first + kir_splice_removed), kir_dynamic_arg0.end()); return kir_splice_out; ")
	return b.String()
}
