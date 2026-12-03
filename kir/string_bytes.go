package kir

import "fmt"

func validateStringBytes(e Expression) error {
	if e.Value != "" || len(e.Arguments) != 1 {
		return fmt.Errorf("string byte conversion requires one operand")
	}
	array, text := e.Type, e.Arguments[0].Type
	if e.Op == "string-from-bytes" {
		array, text = text, array
	}
	n, element, ok := ArrayInfo(array)
	dynamic, dynamicOK := DynamicArrayInfo(array)
	if ((!ok || n > 4096 || element != TypeU8) && (!dynamicOK || dynamic != TypeU8)) || text != TypeString {
		return fmt.Errorf("string byte conversion requires string and a fixed uint8 array of 0..4096 bytes or owning Array<uint8>")
	}
	return nil
}

func emitCPPStringBytes(e Expression, arg string) string {
	prefix := "([&]() noexcept -> " + cppType(e.Type) + " { const auto& kir_bytes_source = " + arg + "; "
	if e.Op == "string-from-bytes" {
		// Iteration also handles empty arrays without passing a null data pointer.
		return prefix + "std::string kir_bytes_result; kir_bytes_result.reserve(kir_bytes_source.size()); for (auto kir_byte : kir_bytes_source) kir_bytes_result.push_back(std::bit_cast<char>(kir_byte)); return kir_bytes_result; }())"
	}
	if _, dynamic := DynamicArrayInfo(e.Type); dynamic {
		return prefix + "std::vector<std::uint8_t> kir_bytes_result; kir_bytes_result.reserve(kir_bytes_source.size()); for (char kir_byte : kir_bytes_source) kir_bytes_result.push_back(static_cast<std::uint8_t>(static_cast<unsigned char>(kir_byte))); return kir_bytes_result; }())"
	}
	n, _, _ := ArrayInfo(e.Type)
	return prefix + fmt.Sprintf("if (kir_bytes_source.size() != %d) kir_trap(); %s kir_bytes_result{}; for (std::size_t kir_i = 0; kir_i < kir_bytes_result.size(); ++kir_i) kir_bytes_result[kir_i] = static_cast<std::uint8_t>(static_cast<unsigned char>(kir_bytes_source[kir_i])); return kir_bytes_result; }())", n, cppType(e.Type))
}
