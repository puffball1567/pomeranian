package kir

import (
	"fmt"
	"strings"
)

func emitCPPDynamicConcat(e Expression, args []string) string {
	borrow := cppDynamicConcatBorrows(e.Arguments)
	var b strings.Builder
	fmt.Fprintf(&b, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, arg := range args {
		binding := "auto"
		if borrow[i] {
			binding = "const auto&"
		}
		fmt.Fprintf(&b, "%s kir_concat_part%d = %s; ", binding, i, arg)
	}
	fmt.Fprintf(&b, "%s kir_concat_result", cppType(e.Type))
	first := 0
	if !borrow[0] && e.Arguments[0].Type == e.Type {
		b.WriteString(" = std::move(kir_concat_part0); ")
		first = 1
	} else {
		b.WriteString("{}; ")
	}
	b.WriteString("const std::size_t kir_concat_sizes[]{")
	for i := first; i < len(args); i++ {
		fmt.Fprintf(&b, "kir_concat_part%d.size(), ", i)
	}
	b.WriteString("}; kir_dynamic_concat_reserve(kir_concat_result, kir_concat_sizes); ")
	for i := first; i < len(args); i++ {
		part := fmt.Sprintf("kir_concat_part%d", i)
		begin, end := part+".begin()", part+".end()"
		if !borrow[i] {
			begin, end = "std::make_move_iterator("+begin+")", "std::make_move_iterator("+end+")"
		}
		fmt.Fprintf(&b, "kir_concat_result.insert(kir_concat_result.end(), %s, %s); ", begin, end)
	}
	b.WriteString("return kir_concat_result; }())")
	return b.String()
}

// Walk the suffix once. An earlier stable source needs a snapshot before
// an operand that could change it. Other computed operands stage by value
// because some projections can still denote lvalues.
func cppDynamicConcatBorrows(args []Expression) []bool {
	borrow := make([]bool, len(args))
	readOnlySuffix := true
	for i := len(args) - 1; i >= 0; i-- {
		borrow[i] = readOnlySuffix && cppStableValueOperand(args[i])
		readOnlySuffix = readOnlySuffix && cppReadOnlyOperand(args[i])
	}
	return borrow
}
