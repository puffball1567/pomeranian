package kir

import (
	"fmt"
	"strings"
)

func validateDynamicInsert(f Function, e Expression) error {
	segment := e.Op == "dynamic-insert-all"
	if len(e.Arguments) < 3 || len(e.Arguments) > 66 ||
		e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" ||
		e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array insertion requires an Array, an index and 1..64 items without unrelated metadata")
	}
	if segment && len(e.Arguments) != 3 {
		return fmt.Errorf("array insertion requires exactly one array segment")
	}
	array := e.Arguments[0].Type
	element, ok := DynamicArrayInfo(array)
	if !ok || !genericCopyValueType(f, element) || e.Type != dynamicArrayResult(array) {
		return fmt.Errorf("array insertion requires copyable Array elements and the matching checked result")
	}
	if !satisfiesIntegerConstraint(f, e.Arguments[1].Type, "integer") {
		return fmt.Errorf("array insertion index must be an integer")
	}
	if segment {
		if !dynamicArraySegmentOf(e.Arguments[2].Type, element) {
			return fmt.Errorf("array insertion segment must be an array of the same element type")
		}
		return nil
	}
	for _, item := range e.Arguments[2:] {
		if item.Type != element {
			return fmt.Errorf("array insertion item type mismatch")
		}
	}
	return nil
}

func dynamicArraySegmentOf(segment, element Type) bool {
	_, fixedElement, fixed := ArrayInfo(segment)
	if fixed {
		return fixedElement == element
	}
	dynamicElement, dynamic := DynamicArrayInfo(segment)
	return dynamic && dynamicElement == element
}

func emitCPPDynamicInsert(e Expression, args []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "([&]() noexcept -> %s { %s kir_insert_result{false, %s}; ",
		cppType(e.Type), cppType(e.Type), args[0])
	fmt.Fprintf(&b, "const auto kir_insert_index = %s; ", args[1])
	borrowed := e.Op == "dynamic-insert-all" && cppStableValueOperand(e.Arguments[2])
	if e.Op == "dynamic-insert-all" {
		binding := "auto"
		if borrowed {
			binding = "const auto&"
		}
		fmt.Fprintf(&b, "%s kir_insert_items = %s; ", binding, args[2])
	} else {
		// List initialization stages each item before a hit/miss is decided.
		element, _ := DynamicArrayInfo(e.Arguments[0].Type)
		fmt.Fprintf(&b, "std::array<%s, %d> kir_insert_items{{%s}}; ", cppType(element), len(args)-2, strings.Join(args[2:], ", "))
	}
	b.WriteString("auto& kir_insert_values = kir_insert_result.F1; ")
	b.WriteString("if (!kir_dynamic_in_range(kir_insert_values, kir_insert_index, true) || kir_insert_items.size() > kir_insert_values.max_size() - kir_insert_values.size()) return kir_insert_result; ")
	if e.Op == "dynamic-insert-all" {
		b.WriteString("if (kir_insert_items.empty()) { kir_insert_result.F0 = true; return kir_insert_result; } ")
	}
	fmt.Fprintf(&b, "using kir_insert_difference = typename %s::difference_type; ", cppType(e.Arguments[0].Type))
	b.WriteString("kir_insert_values.insert(kir_insert_values.begin() + static_cast<kir_insert_difference>(kir_insert_index), ")
	if borrowed {
		b.WriteString("kir_insert_items.begin(), kir_insert_items.end()); ")
	} else {
		b.WriteString("std::make_move_iterator(kir_insert_items.begin()), std::make_move_iterator(kir_insert_items.end())); ")
	}
	b.WriteString("kir_insert_result.F0 = true; return kir_insert_result; }())")
	return b.String()
}
