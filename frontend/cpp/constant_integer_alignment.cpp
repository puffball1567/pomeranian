// @koichiro file
// @spatial
// @initcheck
#include "constant_integer_alignment.hpp"
#include "constant_integer_result.hpp"
#include <bit>
#include <stdexcept>

namespace source_frontend {
bool constant_integer_alignment_kind(const std::string& kind) {
  return kind == "integer-bit-ceil-checked" || kind == "integer-align-up" ||
      kind == "integer-align-down" || kind == "integer-is-aligned";
}

Expression fold_integer_alignment_constant(const Expression& expression) {
  using namespace constant_integer;
  const auto& operand = expression.arguments.front();
  const auto& type = operand.type;
  if (!integer_type(type) || type.front() != 'u')
    throw std::runtime_error("constant integer alignment requires a fixed-width unsigned integer");

  const auto value = literal_bits(operand.text, type);
  const auto& kind = expression.kind;
  if (kind == "integer-bit-ceil-checked") {
    const auto highest = Bits(1) << (width(type) - 1);
    if (value > highest) return checked_integer_result(expression.type, type, false);
    return checked_integer_result(expression.type, type, true, std::bit_ceil(value));
  }

  const auto alignment = literal_bits(expression.arguments.at(1).text, type);
  const bool valid = std::has_single_bit(alignment);
  if (kind == "integer-is-aligned") return boolean_literal(valid && (value & (alignment - 1)) == 0);
  if (!valid) return checked_integer_result(expression.type, type, false);

  const auto low_bits = alignment - 1;
  if (kind == "integer-align-down")
    return checked_integer_result(expression.type, type, true, value & ~low_bits);
  if (value > mask(type) - low_bits) return checked_integer_result(expression.type, type, false);
  return checked_integer_result(expression.type, type, true, (value + low_bits) & ~low_bits);
}
}
