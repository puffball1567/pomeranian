package kir

import (
	"fmt"
	"strings"
)

func validateConsoleValues(fn Function, args []Expression) error {
	if len(args) < 3 || len(args) > 66 || args[0].Type != TypeBool || args[1].Type != TypeBool {
		return fmt.Errorf("console output requires boolean newline and stream selectors followed by 1..64 values")
	}
	for _, arg := range args[2:] {
		if arg.Type != TypeString && arg.Type != TypeBool && !satisfiesTypeParameterConstraint(fn, arg.Type, "number") {
			return fmt.Errorf("console output accepts strings, booleans and numeric scalars")
		}
	}
	return nil
}

func emitCPPConsoleValues(e Expression, args []string) string {
	var out strings.Builder
	names := make([]string, len(args))
	out.WriteString("([&]() noexcept -> bool { ")
	for i, arg := range args {
		names[i] = fmt.Sprintf("kir_console_arg%d", i)
		fmt.Fprintf(&out, "%s %s = %s; ", cppStringOperandBinding(e, i), names[i], arg)
	}
	out.WriteString("return kir_console_write_values(" + strings.Join(names, ", ") + "); }())")
	return out.String()
}

const cppConsoleValuesPrelude = `
#include <charconv>
#include <cmath>
#include <string>
#include <type_traits>

template <typename T> static inline bool kir_console_write_value(std::FILE* stream, const T& value) noexcept {
  if constexpr (std::is_same_v<T, std::string>) {
    return value.empty() || std::fwrite(value.data(), 1, value.size(), stream) == value.size();
  } else if constexpr (std::is_same_v<T, bool>) {
    const std::size_t length = value ? 4 : 5;
    return std::fwrite(value ? "true" : "false", 1, length, stream) == length;
  } else {
    if constexpr (std::is_floating_point_v<T>) {
      if (std::isnan(value)) return std::fwrite("nan", 1, 3, stream) == 3;
    }
    char buffer[64];
    const auto formatted = [&] {
      if constexpr (std::is_floating_point_v<T>)
        return std::to_chars(buffer, buffer + sizeof(buffer), value, std::chars_format::general);
      else
        return std::to_chars(buffer, buffer + sizeof(buffer), value);
    }();
    if (formatted.ec != std::errc{}) return false;
    const auto length = static_cast<std::size_t>(formatted.ptr - buffer);
    return std::fwrite(buffer, 1, length, stream) == length;
  }
}

template <typename First, typename... Rest>
static inline bool kir_console_write_values(bool newline, bool diagnostic, const First& first, const Rest&... rest) noexcept {
  auto* const stream = diagnostic ? stderr : stdout;
  if (!kir_console_write_value(stream, first)) return false;
  if (!((std::fputc(' ', stream) != EOF && kir_console_write_value(stream, rest)) && ...)) return false;
  return !newline || std::fputc('\n', stream) != EOF;
}
`
