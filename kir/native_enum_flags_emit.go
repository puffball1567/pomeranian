package kir

import (
	"fmt"
	"strings"
)

// Work on unsigned underlying bits, then reconstruct the exact representation.
// No header-defined enum operator is invoked by these explicit bit APIs.
func emitCPPNativeEnumFlags(e Expression, args []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, a := range args {
		fmt.Fprintf(&b, "const auto kir_enum_arg%d = %s; ", i, a)
	}
	fmt.Fprintf(&b, "using kir_enum_base = std::underlying_type_t<%s>; using kir_enum_bits = std::make_unsigned_t<kir_enum_base>; const auto kir_enum_left = static_cast<kir_enum_bits>(static_cast<kir_enum_base>(kir_enum_arg0)); ", cppType(e.Arguments[0].Type))
	if len(args) == 2 {
		b.WriteString("const auto kir_enum_right = static_cast<kir_enum_bits>(static_cast<kir_enum_base>(kir_enum_arg1)); ")
	}
	if e.Op == "enum-has-all" {
		b.WriteString("return (kir_enum_left & kir_enum_right) == kir_enum_right; }())")
		return b.String()
	}
	if e.Op == "enum-has-any" {
		b.WriteString("return (kir_enum_left & kir_enum_right) != 0; }())")
		return b.String()
	}
	value := map[string]string{"enum-or": "kir_enum_left | kir_enum_right", "enum-and": "kir_enum_left & kir_enum_right", "enum-xor": "kir_enum_left ^ kir_enum_right", "enum-not": "~kir_enum_left", "enum-without": "kir_enum_left & ~kir_enum_right"}[e.Op]
	fmt.Fprintf(&b, "const auto kir_enum_result = static_cast<kir_enum_bits>(%s); return static_cast<%s>(std::bit_cast<kir_enum_base>(kir_enum_result)); }())", value, cppType(e.Type))
	return b.String()
}
