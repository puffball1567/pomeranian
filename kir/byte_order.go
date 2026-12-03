package kir

import "fmt"

func validateByteOrder(e Expression) error {
	if len(e.Arguments) != 1 {
		return fmt.Errorf("byte conversion requires one operand")
	}
	source := e.Arguments[0].Type
	if e.Op == "bytes-encode-le" || e.Op == "bytes-encode-be" {
		if !isRuntimeInteger(source) || e.Type != ArrayType(bitCastWidth(source), TypeU8) {
			return fmt.Errorf("byte encoding requires an integer and matching byte array result")
		}
	} else {
		if !isRuntimeInteger(e.Type) || source != ArrayType(bitCastWidth(e.Type), TypeU8) {
			return fmt.Errorf("byte decoding requires an integer target and matching byte array")
		}
	}
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("byte conversion carries unrelated metadata")
	}
	return nil
}

func emitCPPByteOrder(e Expression, arg string) string {
	encode := e.Op == "bytes-encode-le" || e.Op == "bytes-encode-be"
	big := e.Op == "bytes-encode-be" || e.Op == "bytes-decode-be"
	width := bitCastWidth(e.Type)
	index := "kir_byte_index"
	if big {
		index = fmt.Sprintf("%d - 1 - kir_byte_index", width)
	}
	prefix := "([&]() noexcept -> " + cppType(e.Type) + " { const auto kir_byte_source = " + arg + "; "
	if encode {
		return prefix + cppType(e.Type) + " kir_byte_result{}; const auto kir_byte_bits = static_cast<std::uint64_t>(kir_byte_source); " + fmt.Sprintf("for (std::size_t kir_byte_index = 0; kir_byte_index < %d; ++kir_byte_index) { kir_byte_result[%s] = static_cast<std::uint8_t>(kir_byte_bits >> (kir_byte_index * 8)); } return kir_byte_result; }())", width, index)
	}
	return prefix + "std::uint64_t kir_byte_bits = 0; " + fmt.Sprintf("for (std::size_t kir_byte_index = 0; kir_byte_index < %d; ++kir_byte_index) { kir_byte_bits |= static_cast<std::uint64_t>(kir_byte_source[%s]) << (kir_byte_index * 8); } return kir_cast<%s>(kir_byte_bits); }())", width, index, cppType(e.Type))
}
