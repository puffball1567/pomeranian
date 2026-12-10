// @koichiro
#include "integer_literals.hpp"
#include <charconv>
#include <cstdint>
#include <stdexcept>

namespace source_frontend {
namespace {
int digit_value(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}
}
std::string normalize_integer_literal(const std::string& spelling) {
  int base = 10;
  std::size_t start = 0;
  if (spelling.size() >= 2 && spelling.at(0) == '0') {
    const auto prefix = spelling.at(1);
    if (prefix == 'x' || prefix == 'X') { base = 16; start = 2; }
    else if (prefix == 'b' || prefix == 'B') { base = 2; start = 2; }
    else if (prefix == 'o' || prefix == 'O') { base = 8; start = 2; }
  }
  std::string digits;
  bool previous_digit = false;
  for (std::size_t i = start; i < spelling.size(); ++i) {
    const char c = spelling.at(i);
    if (c == '_') {
      if (!previous_digit) throw std::runtime_error("numeric separator must be between digits");
      previous_digit = false; continue;
    }
    const auto digit = digit_value(c);
    if (digit < 0 || digit >= base) throw std::runtime_error("invalid digit in integer literal");
    digits += c; previous_digit = true;
  }
  if (!previous_digit) throw std::runtime_error("integer literal must end in a digit");
  std::uint64_t value = 0;
  const auto parsed = std::from_chars(digits.data(), digits.data() + digits.size(), value, base);
  if (parsed.ec != std::errc{} || parsed.ptr != digits.data() + digits.size())
    throw std::runtime_error("integer literal exceeds uint64 magnitude");
  // KIR receives canonical decimal text, so downstream readers cannot treat
  // leading decimal zeroes as an implicit octal prefix.
  return std::to_string(value);
}
}

// @spatial
// @initcheck
