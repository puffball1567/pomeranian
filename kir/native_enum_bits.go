package kir

import "fmt"

func nativeEnumBitOperand(e Expression) bool {
	return len(e.Arguments) > 0 && isNativeEnum(e.Arguments[0].Type)
}

// Native enum bit algorithms reuse the unsigned integer kernels. Signed enum
// representations are interpreted as complete unsigned bit patterns, then
// reconstructed through their exact underlying representation.
func emitCPPNativeEnumBits(e Expression, args []string) string {
	typ := e.Arguments[0].Type
	_, _, base, _ := NativeEnumInfo(typ)
	unsigned := map[Type]Type{TypeI8: TypeU8, TypeU8: TypeU8, TypeI16: TypeU16, TypeU16: TypeU16, TypeI32: TypeU32, TypeU32: TypeU32, TypeI64: TypeU64, TypeU64: TypeU64}[base]
	kernel := e
	kernel.Arguments = append([]Expression(nil), e.Arguments...)
	kernel.Arguments[0].Type = unsigned
	values := append([]string(nil), args...)
	values[0] = fmt.Sprintf("static_cast<%s>(static_cast<%s>(%s))", cppType(unsigned), cppType(base), args[0])
	if e.Type == typ {
		kernel.Type = unsigned
	}
	rebuild := func(value string) string {
		return fmt.Sprintf("static_cast<%s>(std::bit_cast<%s>(%s))", cppType(typ), cppType(base), value)
	}
	if e.Op == "integer-bit-ceil-checked" {
		// This local kernel result avoids adding an otherwise-unused unsigned
		// record type to the module's public structural type inventory.
		return fmt.Sprintf("([&]() noexcept -> %s { struct kir_enum_ceiling_bits { bool F0{}; %s F1{}; }; const auto kir_enum_ceiling = kir_integer_alignment<kir_enum_ceiling_bits, 0>(%s); return {kir_enum_ceiling.F0, %s}; }())", cppType(e.Type), cppType(unsigned), values[0], rebuild("kir_enum_ceiling.F1"))
	}
	var code string
	switch e.Op {
	case "bit-count":
		code = emitCPPBitCount(kernel, values)
	case "bit-transform":
		code = emitCPPBitTransform(kernel, values)
	case "bit-shape":
		code = emitCPPBitShape(kernel, values)
	}
	if e.Type == typ {
		return rebuild(code)
	}
	return code
}
