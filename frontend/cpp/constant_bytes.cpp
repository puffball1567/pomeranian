// @koichiro
#include "constant_bytes.hpp"
#include "constant_integer.hpp"
#include "module_constants.hpp"
#include <charconv>
#include <stdexcept>

namespace source_frontend {
namespace {
std::uint64_t number(const std::string& text, int radix = 10) {
  std::uint64_t result = 0;
  const auto parsed = std::from_chars(text.data(), text.data() + text.size(), result, radix);
  if (parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size())
    throw std::runtime_error("invalid constant byte encoding");
  return result;
}
Expression byte(std::uint64_t value) {
  if (value > 255) throw std::runtime_error("constant byte out of range");
  return Expression{"literal", std::to_string(value), {}, "u8"};
}
Expression string_bytes(const Expression& expression) {
  const auto& source = expression.arguments.at(0);
  if (expression.kind == "string-from-bytes") {
    if (source.arguments.size() > 4096) throw std::runtime_error("constant byte array exceeds 4096 elements");
    constexpr char digits[] = "0123456789abcdef";
    std::string hex;
    hex.reserve(source.arguments.size() * 2);
    for (const auto& item : source.arguments) {
      const auto value = number(item.text);
      if (value > 255) throw std::runtime_error("constant byte out of range");
      hex += digits[(value >> 4) & 15]; hex += digits[value & 15];
    }
    return Expression{"string-literal", hex, {}, "string"};
  }
  const auto end = expression.type.find(':', 6);
  const auto length = number(expression.type.substr(6, end - 6));
  if (length > 4096 || source.text.size() != length * 2)
    throw std::runtime_error("constant stringToBytes requires an exact byte length in 0..4096");
  Expression result{"array-new", "", {}, expression.type};
  result.arguments.reserve(static_cast<std::size_t>(length));
  for (std::size_t i = 0; i < source.text.size(); i += 2)
    result.arguments.push_back(byte(number(source.text.substr(i, 2), 16)));
  return result;
}
}
bool constant_byte_builtin(const std::string& name) {
  return name == "stringFromBytes" || name == "toBytesLE" || name == "toBytesBE";
}
bool constant_byte_kind(const std::string& kind) {
  return kind == "string-from-bytes" || kind == "string-to-bytes" ||
      kind == "bytes-encode-le" || kind == "bytes-encode-be" ||
      kind == "bytes-decode-le" || kind == "bytes-decode-be";
}
Expression fold_byte_constant(const Expression& expression) {
  if (expression.kind == "string-from-bytes" || expression.kind == "string-to-bytes") return string_bytes(expression);
  const auto& source = expression.arguments.at(0);
  const bool encode = expression.kind == "bytes-encode-le" || expression.kind == "bytes-encode-be";
  const bool big = expression.kind == "bytes-encode-be" || expression.kind == "bytes-decode-be";
  const auto& type = encode ? source.type : expression.type;
  const auto length = constant_integer::width(type) / 8;
  if (encode) {
    // Reuse the checked fixed-width conversion, including signed extension.
    const auto bits = number(fold_module_constant(Expression{"convert", "u64", {source}, "u64"}).text);
    Expression result{"array-new", "", {}, expression.type};
    for (unsigned i = 0; i < length; ++i) {
      const auto shift = (big ? length - i - 1 : i) * 8;
      result.arguments.push_back(byte((bits >> shift) & 255));
    }
    return result;
  }
  if (source.arguments.size() != length) throw std::runtime_error("constant byte decoding length mismatch");
  std::uint64_t bits = 0;
  for (unsigned i = 0; i < length; ++i) {
    const auto value = number(source.arguments.at(i).text);
    if (value > 255) throw std::runtime_error("constant byte out of range");
    const auto shift = (big ? length - i - 1 : i) * 8;
    bits |= value << shift;
  }
  const auto text = type.front() == 'i' ? std::to_string(constant_integer::signed_value(bits, type)) : std::to_string(bits);
  return Expression{"literal", text, {}, type};
}
}

// @spatial
// @initcheck
