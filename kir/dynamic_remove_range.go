package kir

import (
	"fmt"
	"strings"
)

func dynamicRangeEditResult(op string, array Type) Type {
	if op == "dynamic-extract-range" || op == "dynamic-exchange-range" {
		return RecordType([]RecordField{
			{Name: "ok", Type: TypeBool}, {Name: "rest", Type: array}, {Name: "value", Type: array},
		})
	}
	return dynamicArrayResult(array)
}

func validateDynamicRemoveRange(f Function, e Expression) error {
	if len(e.Arguments) != 3 || e.Name != "" || e.Target != "" || e.Value != "" ||
		e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array range removal requires a receiver, start and count")
	}
	array := e.Arguments[0].Type
	element, ok := DynamicArrayInfo(array)
	if !ok || !genericCopyValueType(f, element) || e.Type != dynamicRangeEditResult(e.Op, array) {
		return fmt.Errorf("array range removal requires copyable Array elements and a matching checked result")
	}
	for _, argument := range e.Arguments[1:] {
		if !satisfiesIntegerConstraint(f, argument.Type, "integer") {
			return fmt.Errorf("array range removal start and count must be integers")
		}
	}
	return nil
}

func emitCPPDynamicRemoveRange(e Expression, args []string) string {
	extract := e.Op == "dynamic-extract-range"
	var b strings.Builder
	typ := cppType(e.Type)
	fmt.Fprintf(&b, "([&]() noexcept -> %s { %s kir_remove_out{false, %s", typ, typ, args[0])
	if extract {
		b.WriteString(", {}")
	}
	b.WriteString("}; ")
	fmt.Fprintf(&b, "const auto kir_remove_start = %s; const auto kir_remove_count = %s; ", args[1], args[2])
	b.WriteString("auto& kir_remove_rest = kir_remove_out.F1; ")
	b.WriteString("if (!kir_dynamic_in_range(kir_remove_rest, kir_remove_start, true)) return kir_remove_out; ")
	b.WriteString("const auto kir_remove_offset = static_cast<std::size_t>(kir_remove_start); ")
	b.WriteString("if (!kir_dynamic_count_fits(kir_remove_count, kir_remove_rest.size() - kir_remove_offset)) return kir_remove_out; ")
	b.WriteString("kir_remove_out.F0 = true; if (kir_remove_count == 0) return kir_remove_out; ")
	fmt.Fprintf(&b, "using kir_remove_difference = typename %s::difference_type; ", cppType(e.Arguments[0].Type))
	b.WriteString("const auto kir_remove_first = kir_remove_rest.begin() + static_cast<kir_remove_difference>(kir_remove_offset); ")
	b.WriteString("const auto kir_remove_last = kir_remove_first + static_cast<kir_remove_difference>(kir_remove_count); ")
	if extract {
		b.WriteString("auto& kir_remove_value = kir_remove_out.F2; ")
		b.WriteString("kir_remove_value.reserve(static_cast<std::size_t>(kir_remove_count)); ")
		b.WriteString("kir_remove_value.insert(kir_remove_value.end(), std::make_move_iterator(kir_remove_first), std::make_move_iterator(kir_remove_last)); ")
	}
	b.WriteString("kir_remove_rest.erase(kir_remove_first, kir_remove_last); return kir_remove_out; }())")
	return b.String()
}
