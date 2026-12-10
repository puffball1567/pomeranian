// @koichiro
#include "constant_strings.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <algorithm>
#include <charconv>
#include <cstdint>
#include <stdexcept>

namespace source_frontend {
namespace {
constexpr std::size_t byte_limit = 65536;
unsigned nibble(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  throw std::runtime_error("invalid constant string encoding");
}
std::string bytes(const Expression& value) {
  if (value.kind != "string-literal" || value.text.size() % 2 != 0 || value.text.size() / 2 > byte_limit)
    throw std::runtime_error("invalid constant string or 65536-byte limit exceeded");
  std::string result;
  result.reserve(value.text.size() / 2);
  for (std::size_t i = 0; i < value.text.size(); i += 2)
    result.push_back(static_cast<char>(nibble(value.text.at(i)) * 16 + nibble(value.text.at(i + 1))));
  return result;
}
Expression text_value(const std::string& value) {
  if (value.size() > byte_limit) throw std::runtime_error("module constant string exceeds 65536 bytes");
  constexpr char digits[] = "0123456789abcdef";
  std::string hex;
  hex.reserve(value.size() * 2);
  for (unsigned char c : value) { hex += digits[(c >> 4) & 15]; hex += digits[c & 15]; }
  return Expression{"string-literal", hex, {}, "string"};
}
Expression integer(std::int64_t value, const std::string& type = "i64") {
  return Expression{"literal", std::to_string(value), {}, type};
}
Expression boolean(bool value) { return Expression{"boolean", value ? "true" : "false", {}, "bool"}; }
std::uint64_t offset(const Expression& value, std::uint64_t maximum) {
  std::uint64_t result = 0;
  const auto parsed = std::from_chars(value.text.data(), value.text.data() + value.text.size(), result);
  if (parsed.ec != std::errc{} || parsed.ptr != value.text.data() + value.text.size() || result > maximum)
    throw std::runtime_error("module constant string offset or radix out of range");
  return result;
}
std::size_t search_position(const Expression& value, std::size_t size) {
  std::int64_t result = 0;
  const auto& text = value.text;
  const auto parsed = std::from_chars(text.data(), text.data() + text.size(), result);
  if (parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size())
    throw std::runtime_error("invalid module constant string search position");
  if (result < 0) return 0;
  if (result > static_cast<std::int64_t>(size)) return size;
  return static_cast<std::size_t>(result);
}
void append(std::string& result, const std::string& value, std::size_t begin, std::size_t count) {
  const auto size = std::min(count, value.size() - begin);
  if (size > byte_limit - result.size()) throw std::runtime_error("module constant string exceeds 65536 bytes");
  result.append(value, begin, size);
}
Expression replace(const std::string& input, const std::string& needle, const std::string& replacement, bool all) {
  std::string result;
  if (needle.empty()) {
    append(result, replacement, 0, replacement.size());
    if (!all) append(result, input, 0, input.size());
    else for (std::size_t i = 0; i < input.size(); ++i) {
      append(result, input, i, 1);
      append(result, replacement, 0, replacement.size());
    }
  } else {
    std::size_t cursor = 0;
    while (true) {
      const auto match = input.find(needle, cursor);
      if (match == std::string::npos) { append(result, input, cursor, input.size() - cursor); break; }
      append(result, input, cursor, match - cursor);
      append(result, replacement, 0, replacement.size());
      cursor = match + needle.size();
      if (!all) { append(result, input, cursor, input.size() - cursor); break; }
    }
  }
  return text_value(result);
}
Expression format_integer(const Expression& expression) {
  const auto radix = expression.arguments.size() == 2 ? offset(expression.arguments.at(1), 36) : 10;
  if (radix < 2) throw std::runtime_error("module constant radix must be 2..36");
  const auto& value = expression.arguments.at(0);
  char buffer[66];
  std::to_chars_result output{};
  if (value.type.front() == 'i') {
    std::int64_t number = 0;
    const auto parsed = std::from_chars(value.text.data(), value.text.data() + value.text.size(), number);
    if (parsed.ec != std::errc{} || parsed.ptr != value.text.data() + value.text.size()) throw std::runtime_error("invalid signed constant");
    output = std::to_chars(buffer, buffer + sizeof(buffer), number, static_cast<int>(radix));
  } else {
    const auto number = offset(value, UINT64_MAX);
    output = std::to_chars(buffer, buffer + sizeof(buffer), number, static_cast<int>(radix));
  }
  if (output.ec != std::errc{}) throw std::runtime_error("constant integer formatting failed");
  return text_value(std::string(buffer, output.ptr));
}
Expression parse_integer(const Expression& expression) {
  const auto radix = expression.arguments.size() == 2 ? offset(expression.arguments.at(1), 36) : 10;
  if (radix < 2) throw std::runtime_error("module constant radix must be 2..36");
  const auto type = record_field_type(expression.type, "value");
  const auto input = bytes(expression.arguments.at(0));
  bool ok = false;
  std::string value = "0";
  const bool sign = !input.empty() && (input.front() == '+' || input.front() == '-');
  const auto digits = sign ? 1u : 0u;
  if (digits < input.size() && input.at(digits) != '+' && input.at(digits) != '-' &&
      !(input.front() == '-' && type.front() == 'u')) {
    const auto first = input.data() + (input.front() == '+' ? 1 : 0);
    const auto last = input.data() + input.size();
    std::from_chars_result parsed{};
    if (type.front() == 'i') {
      std::int64_t number = 0;
      parsed = std::from_chars(first, last, number, static_cast<int>(radix));
      value = std::to_string(number);
    } else {
      std::uint64_t number = 0;
      parsed = std::from_chars(first, last, number, static_cast<int>(radix));
      value = std::to_string(number);
    }
    ok = parsed.ec == std::errc{} && parsed.ptr == last && literal_fits(value, type);
  }
  return Expression{"record-new", "", {boolean(ok), Expression{"literal", ok ? value : "0", {}, type}},
      expression.type, {"ok", "value"}};
}
}
bool constant_string_builtin(const std::string& name) {
  return name == "len" || name == "slice" || name == "formatInteger" || name == "includes" ||
      name == "indexOf" || name == "lastIndexOf" || name == "startsWith" || name == "endsWith" ||
      name == "replace" || name == "replaceAll";
}
Expression fold_string_constant(const Expression& expression) {
  const auto& kind = expression.kind;
  if (kind == "string-literal") return text_value(bytes(expression));
  if (kind == "string-from-integer") return format_integer(expression);
  if (kind == "string-parse-integer") return parse_integer(expression);
  const auto input = bytes(expression.arguments.at(0));
  if (kind == "string-len") return integer(static_cast<std::int64_t>(input.size()));
  if (kind == "string-index") {
    const auto index = offset(expression.arguments.at(1), input.size());
    if (index == input.size()) throw std::runtime_error("module constant string index out of range");
    return integer(static_cast<unsigned char>(input.at(static_cast<std::size_t>(index))), "u8");
  }
  if (kind == "string-slice") {
    const auto begin = offset(expression.arguments.at(1), input.size());
    const auto end = offset(expression.arguments.at(2), input.size());
    if (begin > end) throw std::runtime_error("module constant string slice is reversed");
    return text_value(input.substr(static_cast<std::size_t>(begin), static_cast<std::size_t>(end - begin)));
  }
  const auto other = bytes(expression.arguments.at(1));
  if (kind == "string-concat") {
    auto result = input; append(result, other, 0, other.size()); return text_value(result);
  }
  if (kind == "string-replace" || kind == "string-replace-all")
    return replace(input, other, bytes(expression.arguments.at(2)), kind == "string-replace-all");
  const bool reverse = kind == "string-find-last" || kind == "string-suffix";
  const auto start = expression.arguments.size() == 3 ?
      search_position(expression.arguments.at(2), input.size()) : reverse ? input.size() : 0;
  if (kind == "string-find" || kind == "string-find-last") {
    const auto found = kind == "string-find" ? input.find(other, start) : input.rfind(other, start);
    return integer(found == std::string::npos ? -1 : static_cast<std::int64_t>(found));
  }
  if (kind == "string-includes") return boolean(input.find(other, start) != std::string::npos);
  if (kind == "string-prefix") return boolean(other.size() <= input.size() - start && input.compare(start, other.size(), other) == 0);
  if (kind == "string-suffix") return boolean(other.size() <= start && input.compare(start - other.size(), other.size(), other) == 0);
  const auto order = input.compare(other);
  if (kind == "string-equal") return boolean(order == 0);
  if (kind == "string-not-equal") return boolean(order != 0);
  if (kind == "string-less") return boolean(order < 0);
  if (kind == "string-less-equal") return boolean(order <= 0);
  if (kind == "string-greater") return boolean(order > 0);
  if (kind == "string-greater-equal") return boolean(order >= 0);
  throw std::runtime_error("unsupported constant string operation: " + kind);
}
}

// @spatial
// @initcheck
