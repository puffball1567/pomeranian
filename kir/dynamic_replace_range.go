package kir

import (
	"fmt"
	"strings"
)

func validateDynamicReplaceRange(f Function, e Expression) error {
	if len(e.Arguments) != 4 || e.Name != "" || e.Target != "" || e.Value != "" ||
		e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array range replacement requires a receiver, start, count and segment")
	}
	array := e.Arguments[0].Type
	element, ok := DynamicArrayInfo(array)
	if !ok || !genericCopyValueType(f, element) || e.Type != dynamicRangeEditResult(e.Op, array) {
		return fmt.Errorf("array range replacement requires copyable Array elements and a matching checked result")
	}
	for _, argument := range e.Arguments[1:3] {
		if !satisfiesIntegerConstraint(f, argument.Type, "integer") {
			return fmt.Errorf("array range replacement start and count must be integers")
		}
	}
	if !dynamicArraySegmentOf(e.Arguments[3].Type, element) {
		return fmt.Errorf("array range replacement segment must be an array of the same element type")
	}
	return nil
}

func emitCPPDynamicReplaceRange(e Expression, args []string) string {
	exchange := e.Op == "dynamic-exchange-range"
	var b strings.Builder
	result := cppType(e.Type)
	fmt.Fprintf(&b, "([&]() noexcept -> %s { %s kir_edit_out{false, %s", result, result, args[0])
	if exchange {
		b.WriteString(", {}")
	}
	b.WriteString("}; ")
	fmt.Fprintf(&b, "const auto kir_edit_start = %s; const auto kir_edit_count = %s; ", args[1], args[2])
	borrowed := cppStableValueOperand(e.Arguments[3])
	binding := "auto"
	if borrowed {
		binding = "const auto&"
	}
	fmt.Fprintf(&b, "%s kir_edit_items = %s; ", binding, args[3])
	b.WriteString(`auto& kir_edit_values = kir_edit_out.F1;
if (!kir_dynamic_in_range(kir_edit_values, kir_edit_start, true)) return kir_edit_out;
const auto kir_edit_offset = static_cast<std::size_t>(kir_edit_start);
if (!kir_dynamic_count_fits(kir_edit_count, kir_edit_values.size() - kir_edit_offset)) return kir_edit_out;
const auto kir_edit_removed_count = static_cast<std::size_t>(kir_edit_count);
const auto kir_edit_incoming = kir_edit_items.size();
if (kir_edit_incoming > kir_edit_values.max_size() - (kir_edit_values.size() - kir_edit_removed_count)) return kir_edit_out;
kir_edit_out.F0 = true;
if (kir_edit_removed_count == 0 && kir_edit_incoming == 0) return kir_edit_out;
using kir_edit_difference = typename std::remove_reference_t<decltype(kir_edit_values)>::difference_type;
const auto kir_edit_first = kir_edit_values.begin() + static_cast<kir_edit_difference>(kir_edit_offset);
const auto kir_edit_last = kir_edit_first + static_cast<kir_edit_difference>(kir_edit_removed_count);
`)

	if exchange {
		b.WriteString(`if (kir_edit_removed_count != 0) {
  auto& kir_edit_removed = kir_edit_out.F2;
  kir_edit_removed.reserve(kir_edit_removed_count);
  kir_edit_removed.insert(kir_edit_removed.end(), std::make_move_iterator(kir_edit_first), std::make_move_iterator(kir_edit_last));
}
`)
	}

	// Overwrite the common span. Only the size difference shifts the suffix.
	b.WriteString("const auto kir_edit_overlap = std::min(kir_edit_incoming, kir_edit_removed_count);\n")
	if borrowed {
		b.WriteString("const auto kir_edit_input = kir_edit_items.begin(); const auto kir_edit_input_end = kir_edit_items.end();\n")
	} else {
		b.WriteString("const auto kir_edit_input = std::make_move_iterator(kir_edit_items.begin()); const auto kir_edit_input_end = std::make_move_iterator(kir_edit_items.end());\n")
	}

	b.WriteString(`if (kir_edit_overlap != 0)
  std::copy_n(kir_edit_input, kir_edit_overlap, kir_edit_first);
if (kir_edit_incoming < kir_edit_removed_count)
  kir_edit_values.erase(kir_edit_first + static_cast<kir_edit_difference>(kir_edit_overlap), kir_edit_last);
else if (kir_edit_incoming > kir_edit_removed_count)
  kir_edit_values.insert(kir_edit_last, kir_edit_input + static_cast<kir_edit_difference>(kir_edit_overlap), kir_edit_input_end);
return kir_edit_out; }())`)
	return b.String()
}
