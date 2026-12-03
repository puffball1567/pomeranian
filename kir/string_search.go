package kir

import (
	"fmt"
	"strings"
)

func isStringSearch(op string) bool {
	return op == "string-find" || op == "string-find-last" || op == "string-includes" || op == "string-prefix" || op == "string-suffix"
}

func validateStringSearch(e Expression) error {
	want := TypeBool
	if e.Op == "string-find" || e.Op == "string-find-last" {
		want = TypeI64
	}
	if (len(e.Arguments) != 2 && len(e.Arguments) != 3) || e.Type != want || e.Value != "" ||
		e.Arguments[0].Type != TypeString || e.Arguments[1].Type != TypeString {
		return fmt.Errorf("string search requires two strings, an optional int64 position and a matching result")
	}
	if len(e.Arguments) == 3 && e.Arguments[2].Type != TypeI64 {
		return fmt.Errorf("string search position must be int64")
	}
	return nil
}

func emitCPPStringSearch(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i := 0; i < 2; i++ {
		fmt.Fprintf(&out, "%s kir_text_%d = %s; ", cppStringOperandBinding(e, i), i, args[i])
	}
	// Operands and the explicit position are evaluated before range checking,
	// even when the input or needle is empty.
	if len(args) == 3 {
		fmt.Fprintf(&out, "const std::int64_t kir_text_position = %s; ", args[2])
	}
	// Validate the representable byte length even when a default zero search
	// offset does not otherwise need the size in the generated expression.
	out.WriteString("[[maybe_unused]] const auto kir_text_size = kir_string_size(kir_text_0); ")
	position := "0"
	if e.Op == "string-find-last" || e.Op == "string-suffix" {
		position = "kir_text_size"
	}
	if len(args) == 3 {
		// Clamp by signed comparisons before conversion: INT64_MIN stays zero
		// and INT64_MAX never participates in unchecked endpoint arithmetic.
		position = "kir_text_position < 0 ? 0 : (kir_text_position > kir_text_size ? kir_text_size : kir_text_position)"
	}
	out.WriteString("const auto kir_text_offset = static_cast<std::size_t>(" + position + "); ")
	switch e.Op {
	case "string-find", "string-find-last", "string-includes":
		method := "find"
		if e.Op == "string-find-last" {
			method = "rfind"
		}
		fmt.Fprintf(&out, "const auto kir_text_match = kir_text_0.%s(kir_text_1, kir_text_offset); ", method)
		if e.Op == "string-includes" {
			out.WriteString("return kir_text_match != std::string::npos; ")
		} else {
			out.WriteString("return kir_text_match == std::string::npos ? -1 : static_cast<std::int64_t>(kir_text_match); ")
		}
	case "string-prefix":
		out.WriteString("return kir_text_1.size() <= kir_text_0.size() - kir_text_offset && kir_text_0.compare(kir_text_offset, kir_text_1.size(), kir_text_1) == 0; ")
	case "string-suffix":
		out.WriteString("return kir_text_1.size() <= kir_text_offset && kir_text_0.compare(kir_text_offset - kir_text_1.size(), kir_text_1.size(), kir_text_1) == 0; ")
	}
	out.WriteString("}())")
	return out.String()
}
