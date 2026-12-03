package kir

import (
	"fmt"
	"strings"
)

func validateArrayConcat(e Expression) error {
	if len(e.Arguments) < 2 || len(e.Arguments) > 64 {
		return fmt.Errorf("array concat requires 2..64 arrays")
	}
	length, element, ok := ArrayInfo(e.Type)
	if !ok || length > 4096 {
		return fmt.Errorf("array concat requires a fixed array result of at most 4096 elements")
	}
	var total uint64
	for _, a := range e.Arguments {
		n, t, ok := ArrayInfo(a.Type)
		if !ok || t != element {
			return fmt.Errorf("array concat element type mismatch")
		}
		total += n
	}
	if total != length {
		return fmt.Errorf("array concat result length mismatch")
	}
	if e.Name != "" || e.Operator != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array concat cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPArrayConcat(e Expression, args []string) string {
	var out strings.Builder
	_, element, _ := ArrayInfo(e.Type)
	moveStrings := fixedStringValue(element)
	items := make([]string, len(args))
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, arg := range args {
		name := fmt.Sprintf("kir_concat_arg%d", i)
		item := name + "[kir_concat_index]"
		if moveStrings {
			borrowed := stageCPPValueInput(&out, e, i, name, arg)
			item = cppMovePrivateValue(item, borrowed)
		} else {
			fmt.Fprintf(&out, "%s %s = %s; ", cppArrayReadBinding(e, i), name, arg)
		}
		items[i] = item
	}
	fmt.Fprintf(&out, "%s kir_concat_result{}; std::size_t kir_concat_offset = 0; ", cppType(e.Type))
	for i, item := range items {
		fmt.Fprintf(&out, "for (std::size_t kir_concat_index = 0; kir_concat_index < kir_concat_arg%d.size(); ++kir_concat_index) { kir_concat_result[kir_concat_offset++] = %s; } ", i, item)
	}
	out.WriteString("return kir_concat_result; }())")
	return out.String()
}
