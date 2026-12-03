package kir

import (
	"fmt"
	"strings"
)

func pairTupleType(left, right Type) Type {
	return RecordType([]RecordField{{Name: "item_00", Type: left}, {Name: "item_01", Type: right}})
}

func validateTupleSequence(function Function, e Expression) error {
	if len(e.Arguments) != 1 || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("tuple sequence operation requires one tuple without unrelated metadata")
	}
	source := e.Arguments[0].Type
	if _, ok := RecordInfo(source); !ok {
		return fmt.Errorf("tuple sequence operation requires positional record storage")
	}
	elements, ok := tupleSegmentTypes(source)
	if !ok {
		return fmt.Errorf("tuple sequence operation requires bounded positional fields")
	}
	if e.Op == "tuple-length" {
		if e.Type != TypeI64 {
			return fmt.Errorf("tuple length requires an int64 result")
		}
		return nil
	}
	count, element, array := ArrayInfo(e.Type)
	if e.Op != "tuple-to-array" || !array || count != uint64(len(elements)) || !genericCopyValueType(function, element) {
		return fmt.Errorf("tuple conversion requires a matching copyable fixed array")
	}
	for _, typ := range elements {
		if typ != element {
			return fmt.Errorf("tuple conversion requires identical element types")
		}
	}
	return nil
}

// Length observes its operand without copying or transferring its owners.
// Conversion snapshots the whole tuple before moving its private fields.
func emitCPPTupleSequence(e Expression, args []string) string {
	elements, _ := tupleSegmentTypes(e.Arguments[0].Type)
	if e.Op == "tuple-length" {
		return fmt.Sprintf("([&]() noexcept -> std::int64_t { auto&& kir_tuple = %s; static_cast<void>(kir_tuple); return %d; }())", args[0], len(elements))
	}
	var values []string
	for i := range elements {
		values = append(values, fmt.Sprintf("std::move(kir_tuple.%s)", recordSlot(i)))
	}
	return fmt.Sprintf("([&]() noexcept -> %s { [[maybe_unused]] auto kir_tuple = %s; return %s{%s}; }())", cppType(e.Type), args[0], cppType(e.Type), strings.Join(values, ", "))
}
