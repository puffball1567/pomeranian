package kir

import (
	"fmt"
	"strings"
)

func arrayRangeEditOperation(op string) bool {
	return op == "array-fill-range" || op == "array-copy-within"
}

func moduleUsesArrayRangeEdit(m Module) bool {
	used := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { used = used || arrayRangeEditOperation(e.Op) })
	}
	return used
}

func validateArrayRangeEdit(f Function, e Expression) error {
	minimum, firstPosition := 3, 1
	if e.Op == "array-fill-range" {
		minimum, firstPosition = 2, 2
	}
	if !arrayRangeEditOperation(e.Op) || len(e.Arguments) < minimum || len(e.Arguments) > 4 ||
		e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" ||
		len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array range edit requires operands without unrelated metadata")
	}
	source := e.Arguments[0].Type
	length, element, fixed := ArrayInfo(source)
	var owning bool
	if !fixed {
		element, owning = DynamicArrayInfo(source)
	}
	if (!fixed && !owning) || length > 4096 || e.Type != source || !genericCopyValueType(f, element) {
		return fmt.Errorf("array range edit requires matching fixed or owning arrays with copyable elements")
	}
	if e.Op == "array-fill-range" && e.Arguments[1].Type != element {
		return fmt.Errorf("toFilled value must match the array element type")
	}
	for _, position := range e.Arguments[firstPosition:] {
		if position.Type != TypeI64 {
			return fmt.Errorf("array range positions must be int64")
		}
	}
	return nil
}

func emitCPPArrayRangeEdit(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { auto kir_edit_result = %s; ", cppType(e.Type), args[0])
	for i, arg := range args[1:] {
		binding := "const auto"
		if e.Op == "array-fill-range" && i == 0 {
			binding = cppArrayReadBinding(e, 1)
		}
		fmt.Fprintf(&out, "%s kir_edit_arg%d = %s; ", binding, i+1, arg)
	}
	const size = "kir_edit_result.size()"
	first := "std::size_t{0}"
	if len(args) >= 3 {
		first = "kir_dynamic_offset(" + size + ", kir_edit_arg2)"
	}
	last := size
	if len(args) == 4 {
		last = "kir_dynamic_offset(" + size + ", kir_edit_arg3)"
	}
	if e.Op == "array-fill-range" {
		fmt.Fprintf(&out, "kir_array_fill_range(kir_edit_result, kir_edit_arg1, %s, %s); ", first, last)
	} else {
		fmt.Fprintf(&out, "kir_array_copy_within(kir_edit_result, kir_dynamic_offset(%s, kir_edit_arg1), %s, %s); ", size, first, last)
	}
	out.WriteString("return kir_edit_result; }())")
	return out.String()
}

const cppArrayRangeBoundsPrelude = `
#include <cstddef>
inline std::size_t kir_dynamic_offset(std::size_t length, std::int64_t index) noexcept {
  if (index >= 0) return static_cast<std::uint64_t>(index) >= length ? length : static_cast<std::size_t>(index);
  const auto distance = std::uint64_t{0} - static_cast<std::uint64_t>(index);
  return distance > length ? 0 : length - static_cast<std::size_t>(distance);
}
`

const cppArrayRangeEditPrelude = `
template <typename Range, typename T>
static inline void kir_array_fill_range(Range& result, const T& value, std::size_t first, std::size_t last) {
  if (first >= last) return;
  const auto begin = result.begin();
  auto output = begin + first;
  const auto stop = begin + last;
  for (; output != stop; ++output) *output = value;
}
template <typename Range>
static inline void kir_array_copy_within(Range& result, std::size_t target, std::size_t first, std::size_t last) {
  if (first >= last || target == first) return;
  const auto available = result.size() - target;
  const auto span = last - first;
  const auto count = span < available ? span : available;
  if (count == 0) return;
  const auto begin = result.begin();
  if (target > first) {
    auto output = begin + (target + count);
    auto input = begin + (first + count);
    const auto stop = begin + first;
    while (input != stop) {
      --output;
      --input;
      *output = *input;
    }
  } else {
    auto output = begin + target;
    auto input = begin + first;
    const auto stop = input + count;
    while (input != stop) {
      *output = *input;
      ++output;
      ++input;
    }
  }
}
`
