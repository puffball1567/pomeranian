package kir

import (
	"fmt"
	"strings"
)

func validateArrayFlat(e Expression) error {
	return validateArrayFlatForFunction(Function{}, e)
}

func validateArrayFlatForFunction(function Function, e Expression) error {
	if e.Op != "array-flat" || len(e.Arguments) != 1 {
		return fmt.Errorf("array flat requires one argument")
	}
	if element, dynamic := dynamicArrayFlatElement(e.Arguments[0].Type); dynamic {
		if e.Type != DynamicArrayType(element) || !genericCopyValueType(function, element) {
			return fmt.Errorf("dynamic flat requires matching owning result and provably copyable elements")
		}
		return validateArrayFlatMetadata(e)
	}
	rows, row, ok := ArrayInfo(e.Arguments[0].Type)
	if !ok || rows > 4096 {
		return fmt.Errorf("array flat requires bounded fixed-array input")
	}
	columns, element, ok := ArrayInfo(row)
	if !ok || columns > 4096 || (columns != 0 && rows > 4096/columns) || e.Type != ArrayType(rows*columns, element) {
		return fmt.Errorf("array flat requires matching flattened shape and element type")
	}
	return validateArrayFlatMetadata(e)
}

func validateArrayFlatMetadata(e Expression) error {
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array flat carries unrelated metadata")
	}
	return nil
}

func emitCPPArrayFlat(e Expression, input string) string {
	if isDynamicArray(e.Type) {
		return emitCPPDynamicArrayFlat(e, input)
	}
	var out strings.Builder
	_, element, _ := ArrayInfo(e.Type)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	binding := "const auto&"
	move := stageCPPFlatInput(&out, e, input, element)
	if move {
		binding = "auto&"
	}
	// Validated shapes guarantee that each result element is assigned once.
	fmt.Fprintf(&out, "%s kir_flat_result; std::size_t kir_flat_index = 0; ", cppType(e.Type))
	fmt.Fprintf(&out, "for (%[1]s kir_flat_row : kir_flat_input) { for (%[1]s kir_flat_value : kir_flat_row) { kir_flat_result[kir_flat_index++] = %[2]s; } } ",
		binding, cppMovePrivateValue("kir_flat_value", !move))
	out.WriteString("return kir_flat_result; }())")
	return out.String()
}
