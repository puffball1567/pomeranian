package kir

import (
	"fmt"
	"strings"
)

// A mixed two-layer shape produces owning storage. Pure fixed arrays retain
// their exact compile-time extent and the existing fixed-array lowering.
func dynamicArrayFlatElement(input Type) (Type, bool) {
	row, outerDynamic := DynamicArrayInfo(input)
	if !outerDynamic {
		n, fixedRow, ok := ArrayInfo(input)
		if !ok || n > 4096 {
			return "", false
		}
		row = fixedRow
	}
	if row == "" {
		return "", false
	}
	element, innerDynamic := DynamicArrayInfo(row)
	if !innerDynamic {
		n, fixedElement, ok := ArrayInfo(row)
		if !ok || n > 4096 {
			return "", false
		}
		element = fixedElement
	}
	return element, element != "" && (outerDynamic || innerDynamic) && isDynamicArray(DynamicArrayType(element))
}

// Stage once, then copy or move one level in row-major order.
// Capacity grows from actual row contents; empty rows never force allocation.
func emitCPPDynamicArrayFlat(e Expression, input string) string {
	var out strings.Builder
	element, _ := DynamicArrayInfo(e.Type)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	binding := "const auto&"
	begin, end := "kir_flat_row.begin()", "kir_flat_row.end()"
	if stageCPPFlatInput(&out, e, input, element) {
		binding = "auto&"
		begin, end = "std::make_move_iterator("+begin+")", "std::make_move_iterator("+end+")"
	}
	fmt.Fprintf(&out, "%s kir_flat_result; for (%s kir_flat_row : kir_flat_input) { ", cppType(e.Type), binding)
	fmt.Fprintf(&out, "if (!kir_flat_row.empty()) kir_flat_result.insert(kir_flat_result.end(), %s, %s); ", begin, end)
	out.WriteString("} return kir_flat_result; }())")
	return out.String()
}
