package kir

import "fmt"

func validateStringInteger(e Expression) error {
	return validateFunctionStringInteger(Function{}, e)
}

func validateFunctionStringInteger(function Function, e Expression) error {
	if e.Op != "string-from-integer" && e.Op != "string-parse-integer" {
		return fmt.Errorf("unknown integer text conversion")
	}
	if len(e.Arguments) < 1 || len(e.Arguments) > 2 || e.Value != "" || e.Name != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("integer text conversion requires a value and optional radix, without unrelated metadata")
	}
	if len(e.Arguments) == 2 && !satisfiesIntegerConstraint(function, e.Arguments[1].Type, "integer") {
		return fmt.Errorf("integer radix requires a fixed-width integer")
	}
	if e.Op == "string-from-integer" {
		if !satisfiesIntegerConstraint(function, e.Arguments[0].Type, "integer") || e.Type != TypeString {
			return fmt.Errorf("integer formatting requires an integer operand and string result")
		}
		return nil
	}
	fields, ok := RecordInfo(e.Type)
	if !ok || len(fields) != 2 || fields[0].Name != "ok" || fields[0].Type != TypeBool || fields[1].Name != "value" || !satisfiesIntegerConstraint(function, fields[1].Type, "integer") || e.Arguments[0].Type != TypeString {
		return fmt.Errorf("integer parsing requires a string and {ok:bool,value:integer} result")
	}
	return nil
}

func emitCPPStringInteger(e Expression, args []string) string {
	arg := args[0]
	radix := "10"
	prefix := ""
	if len(args) == 2 {
		// Snapshot the value before evaluating the radix; C++ call arguments
		// alone do not provide the source language's left-to-right ordering.
		prefix = fmt.Sprintf("([&]() noexcept -> %s { const auto kir_integer_value = %s; const auto kir_integer_base = %s; return ", cppType(e.Type), args[0], args[1])
		arg, radix = "kir_integer_value", "kir_integer_base"
	}
	var call string
	if e.Op == "string-from-integer" {
		call = "kir_format_integer(" + arg + ", " + radix + ")"
	} else {
		fields, _ := RecordInfo(e.Type)
		call = fmt.Sprintf("kir_parse_integer<%s, %s>(%s, %s)", cppType(e.Type), cppType(fields[1].Type), arg, radix)
	}
	if prefix != "" {
		return prefix + call + "; }())"
	}
	return call
}

const cppStringIntegerPrelude = `
#include <charconv>

template <typename B> static inline int kir_integer_radix(B base) noexcept {
  const auto radix = kir_shift_count(base);
  if (radix < 2 || radix > 36) kir_trap();
  return static_cast<int>(radix);
}
template <typename T, typename B> static inline std::string kir_format_integer(T value, B base) noexcept {
  const auto radix = kir_integer_radix(base);
  char buffer[66];
  const auto result = std::to_chars(buffer, buffer + sizeof(buffer), value, radix);
  if (result.ec != std::errc{}) kir_trap();
  return std::string(buffer, result.ptr);
}
template <typename R, typename T, typename B> static inline R kir_parse_integer(const std::string& text, B base) noexcept {
  const auto radix = kir_integer_radix(base);
  if (text.empty()) return R{false, T{}};
  std::size_t digits = 0;
  if (text[0] == '+' || text[0] == '-') {
    if (text[0] == '-' && !std::numeric_limits<T>::is_signed) return R{false, T{}};
    digits = 1;
  }
  if (digits == text.size()) return R{false, T{}};
  if (text[digits] == '+' || text[digits] == '-') return R{false, T{}};
  const auto first = text.data() + (text[0] == '+' ? 1 : 0);
  const auto last = text.data() + text.size();
  T value{};
  const auto result = std::from_chars(first, last, value, radix);
  if (result.ec != std::errc{} || result.ptr != last) return R{false, T{}};
  return R{true, value};
}
`
