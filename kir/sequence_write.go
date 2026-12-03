package kir

import (
	"fmt"
	"strings"
)

func sequenceWriteOperation(op string) bool {
	return op == "sequence-with" || op == "sequence-write"
}

func validateSequenceWrite(f Function, e Expression) error {
	if !sequenceWriteOperation(e.Op) || len(e.Arguments) != 3 || e.Name != "" || e.Target != "" ||
		e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("checked sequence write requires three operands without unrelated metadata")
	}
	source := e.Arguments[0].Type
	if e.Op == "sequence-write" && source != TypeString {
		return fmt.Errorf("sequence-write requires a byte string")
	}
	element, err := checkedSequenceElement(f, source, e.Arguments[1].Type)
	if err != nil {
		return err
	}
	if e.Arguments[2].Type != element || e.Type != dynamicArrayResult(source) {
		return fmt.Errorf("checked sequence write requires a matching replacement and ok/value result")
	}
	return nil
}

func emitCPPSequenceWrite(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { %s kir_sequence_result{false, %s}; ",
		cppType(e.Type), cppType(e.Type), args[0])
	fmt.Fprintf(&out, "const auto kir_sequence_index = %s; ", args[1])
	binding, replacement := "auto", "std::move(kir_sequence_replacement)"
	if cppStableValueOperand(e.Arguments[2]) {
		binding, replacement = "const auto&", "kir_sequence_replacement"
	}
	if e.Arguments[0].Type == TypeString {
		replacement = "static_cast<char>(kir_sequence_replacement)"
	}
	fmt.Fprintf(&out, "%s kir_sequence_replacement = %s; ", binding, args[2])
	fmt.Fprintf(&out, "const auto kir_sequence_offset = kir_sequence_position(kir_sequence_result.F1.size(), kir_sequence_index, %t); ",
		e.Op == "sequence-with")
	out.WriteString("if (kir_sequence_offset >= kir_sequence_result.F1.size()) return kir_sequence_result; ")
	fmt.Fprintf(&out, "kir_sequence_result.F1.at(kir_sequence_offset) = %s; ", replacement)
	out.WriteString("kir_sequence_result.F0 = true; return kir_sequence_result; }())")
	return out.String()
}
