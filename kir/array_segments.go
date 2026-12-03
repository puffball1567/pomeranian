package kir

import (
	"fmt"
	"strings"
)

func moduleUsesArraySegments(module Module) bool {
	used := false
	for _, function := range module.Functions {
		walkStatementExpressions(function.Body, func(e Expression) {
			used = used || e.Op == "array-chunks" || e.Op == "array-windows"
		})
	}
	return used
}

const cppArraySegmentsPrelude = `
template <typename I>
static inline std::uint64_t kir_segment_extent(I value) noexcept {
  return value > I{0} ? static_cast<std::uint64_t>(value) : std::uint64_t{0};
}
`

func arraySegmentResult(element Type) Type {
	return dynamicArrayResult(DynamicArrayType(DynamicArrayType(element)))
}

func validateArraySegments(f Function, e Expression) error {
	maximum := 2
	if e.Op == "array-windows" {
		maximum = 3
	}
	if len(e.Arguments) < 2 || len(e.Arguments) > maximum || e.Name != "" || e.Target != "" ||
		e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array segments require an array, a width and, for windows, an optional step")
	}
	element, ok := valueArrayElement(e.Arguments[0].Type)
	if !ok || !genericCopyValueType(f, element) || e.Type != arraySegmentResult(element) {
		return fmt.Errorf("array segments require copyable elements and a matching checked array of arrays")
	}
	for _, size := range e.Arguments[1:] {
		if !satisfiesIntegerConstraint(f, size.Type, "integer") {
			return fmt.Errorf("array segment width and step must be integers")
		}
	}
	return nil
}

func emitCPPArraySegments(e Expression, args []string) string {
	chunks := e.Op == "array-chunks"
	binding := cppArrayReadBinding(e, 0)
	move := chunks && binding != "const auto&"
	if move {
		binding = "auto"
	}

	var out strings.Builder
	typ := cppType(e.Type)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { %s kir_segment_input = %s; const auto kir_segment_width_u64 = kir_segment_extent(%s); ",
		typ, binding, args[0], args[1])
	if !chunks {
		step := "std::uint64_t{1}"
		if len(args) == 3 {
			step = "kir_segment_extent(" + args[2] + ")"
		}
		fmt.Fprintf(&out, "const auto kir_segment_step = %s; ", step)
	}
	fmt.Fprintf(&out, "%s kir_segment_out{}; if (kir_segment_width_u64 == 0", typ)
	if !chunks {
		out.WriteString(" || kir_segment_step == 0")
	}
	out.WriteString(`) return kir_segment_out;
const auto kir_segment_size = kir_segment_input.size();
auto& kir_segment_rows = kir_segment_out.F1;
`)
	if chunks {
		out.WriteString(`if (kir_segment_size == 0) { kir_segment_out.F0 = true; return kir_segment_out; }
const auto kir_segment_width = kir_segment_width_u64 < kir_segment_size
  ? static_cast<std::size_t>(kir_segment_width_u64) : kir_segment_size;
const auto kir_segment_count = 1 + (kir_segment_size - 1) / kir_segment_width;
`)
	} else {
		out.WriteString(`if (kir_segment_width_u64 > kir_segment_size) { kir_segment_out.F0 = true; return kir_segment_out; }
const auto kir_segment_width = static_cast<std::size_t>(kir_segment_width_u64);
const auto kir_segment_last = kir_segment_size - kir_segment_width;
const auto kir_segment_count = 1 + kir_segment_last / kir_segment_step;
`)
	}
	out.WriteString(`if (kir_segment_count > kir_segment_rows.max_size()) return kir_segment_out;
kir_segment_rows.reserve(static_cast<std::size_t>(kir_segment_count));
using kir_segment_difference = typename std::remove_cvref_t<decltype(kir_segment_input)>::difference_type;
const auto kir_segment_begin = kir_segment_input.begin();
std::size_t kir_segment_start = 0;
`)
	if chunks {
		out.WriteString(`while (kir_segment_start < kir_segment_size) {
  const auto kir_segment_length = std::min(kir_segment_width, kir_segment_size - kir_segment_start);
`)
	} else {
		out.WriteString("for (;;) { const auto kir_segment_length = kir_segment_width;\n")
	}
	out.WriteString(`const auto kir_segment_first = kir_segment_begin + static_cast<kir_segment_difference>(kir_segment_start);
const auto kir_segment_end = kir_segment_first + static_cast<kir_segment_difference>(kir_segment_length);
`)
	if move {
		out.WriteString("kir_segment_rows.emplace_back(std::make_move_iterator(kir_segment_first), std::make_move_iterator(kir_segment_end));\n")
	} else {
		out.WriteString("kir_segment_rows.emplace_back(kir_segment_first, kir_segment_end);\n")
	}
	if chunks {
		out.WriteString("kir_segment_start += kir_segment_length;\n")
	} else {
		out.WriteString(`if (kir_segment_step > kir_segment_last - kir_segment_start) break;
kir_segment_start += static_cast<std::size_t>(kir_segment_step);
`)
	}
	out.WriteString("} kir_segment_out.F0 = true; return kir_segment_out; }())")
	return out.String()
}
