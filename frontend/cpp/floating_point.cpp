// @koichiro
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include "integer_literals.hpp"
#include <charconv>
#include <cmath>
#include <stdexcept>

namespace source_frontend {
namespace {
bool digit(char c) { return c >= '0' && c <= '9'; }
bool alphanumeric(char c) {
  return digit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_';
}
bool member_dot(const std::string& source, std::size_t position) {
  if (position + 1 >= source.size() || source.at(position) != '.') return false;
  const auto next = source.at(position + 1);
  if (!alphanumeric(next) || digit(next)) return false;
  // A trailing decimal point may precede an exponent, as in 1.e+2. Other
  // identifier starts belong to the member token: 42.Project(), 2.eWord().
  if ((next == 'e' || next == 'E') && position + 2 < source.size()) {
    const auto exponent = source.at(position + 2);
    if (digit(exponent) || exponent == '+' || exponent == '-') return false;
  }
  return true;
}
template <typename T> void check_literal(const std::string& text) {
  T value = 0;
  const auto parsed = std::from_chars(text.data(), text.data() + text.size(), value, std::chars_format::general);
  if (parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size() || !std::isfinite(value))
    throw std::runtime_error("floating literal is malformed, overflows or underflows: " + text);
}
}
bool floating_type(const std::string& type) { return type == "f32" || type == "f64"; }
bool numeric_type(const std::string& type) { return integer_type(type) || floating_type(type); }
bool floating_spelling(const std::string& text) { return text.find_first_of(".eE") != std::string::npos; }
bool floating_arithmetic(const std::string& operation) {
  return operation == "+" || operation == "-" || operation == "*" || operation == "/";
}
std::string numeric_literal_token(const std::string& source, std::size_t& position) {
  const auto start = position;
  if (source.at(position) == '0' && position + 1 < source.size() &&
      std::string("xXbBoO").find(source.at(position + 1)) != std::string::npos) {
    while (position < source.size() && alphanumeric(source.at(position))) ++position;
    return normalize_integer_literal(source.substr(start, position - start));
  }
  while (position < source.size() && (digit(source.at(position)) || source.at(position) == '_')) ++position;
  if (position < source.size() && source.at(position) == '.' && !member_dot(source, position)) {
    ++position;
    while (position < source.size() && (digit(source.at(position)) || source.at(position) == '_')) ++position;
  }
  if (position < source.size() && (source.at(position) == 'e' || source.at(position) == 'E')) {
    ++position;
    if (position < source.size() && (source.at(position) == '+' || source.at(position) == '-')) ++position;
  }
  while (position < source.size() && alphanumeric(source.at(position))) ++position;
  const auto text = source.substr(start, position - start);
  if (!floating_spelling(text)) return normalize_integer_literal(text);
  if (text.size() > 256) throw std::runtime_error("floating literal exceeds 256 bytes");
  std::string normalized;
  for (std::size_t i = 0; i < text.size(); ++i) {
    const auto c = text.at(i);
    if (c == '_') {
      if (i == 0 || i + 1 == text.size() || !digit(text.at(i - 1)) || !digit(text.at(i + 1)))
        throw std::runtime_error("floating separators must occur between digits");
    } else normalized += c;
  }
  return normalized;
}
void check_floating_literal(const std::string& text, const std::string& type) {
  if (type == "f32") check_literal<float>(text);
  else if (type == "f64") check_literal<double>(text);
  else throw std::runtime_error("floating literal requires float32 or float64");
}
}

// @spatial
// @initcheck
