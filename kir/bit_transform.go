package kir

import "fmt"

func validateBitTransform(e Expression) error {
	return validateFunctionBitTransform(Function{}, e)
}

func validateFunctionBitTransform(function Function, e Expression) error {
	rotation := e.Operator == "rotateLeft" || e.Operator == "rotateRight"
	if !rotation && e.Operator != "reverseBits" && e.Operator != "reverseBytes" {
		return fmt.Errorf("unknown bit transform")
	}
	arity := 1
	if rotation {
		arity = 2
	}
	if len(e.Arguments) != arity {
		return fmt.Errorf("bit transform argument count mismatch")
	}
	if !isNativeEnum(e.Type) && !satisfiesIntegerConstraint(function, e.Type, "unsignedInteger") {
		return fmt.Errorf("bit transform requires unsigned integer or unsignedInteger result")
	}
	if e.Arguments[0].Type != e.Type {
		return fmt.Errorf("bit transform operand/result width mismatch")
	}
	if rotation && !satisfiesIntegerConstraint(function, e.Arguments[1].Type, "integer") {
		return fmt.Errorf("rotation count requires a fixed-width integer")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bit transform cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPBitTransform(e Expression, args []string) string {
	width := "std::numeric_limits<" + cppType(e.Type) + ">::digits"
	start := "([&]() noexcept -> " + cppType(e.Type) + " { const auto kir_bits_value = " + args[0] + "; "
	if e.Operator == "rotateLeft" || e.Operator == "rotateRight" {
		op := "rotl"
		if e.Operator == "rotateRight" {
			op = "rotr"
		}
		return start + "const auto kir_bits_count = " + args[1] + "; return std::" + op + "(static_cast<" + cppType(e.Type) + ">(kir_bits_value), static_cast<int>(kir_bits_count % " + width + ")); }())"
	}
	step, mask := 1, "1"
	if e.Operator == "reverseBytes" {
		step, mask = 8, "255"
	}
	return start + fmt.Sprintf("std::uint64_t kir_bits_input = static_cast<std::uint64_t>(kir_bits_value), kir_bits_result = 0; for (unsigned kir_bits_index = 0; kir_bits_index < %s; kir_bits_index += %d) { kir_bits_result = (kir_bits_result << %d) | (kir_bits_input & %s); kir_bits_input >>= %d; } return static_cast<%s>(kir_bits_result); }())", width, step, step, mask, step, cppType(e.Type))
}
