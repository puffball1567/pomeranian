// @spatial
// @initcheck
// @koichiro
#include "constant_integer_operations.hpp"
#include "constant_integer_result.hpp"
#include "integer_number_theory.hpp"
#include "integer_safe.hpp"
#include <numeric>

namespace source_frontend {
namespace {
using namespace constant_integer;

Expression checked_result(const Expression& expression, bool ok, Bits bits = 0) {
  return checked_integer_result(expression.type, expression.arguments.front().type, ok, bits);
}

Expression fold_binary(const Expression& expression, const std::string& type, Bits left, Bits right) {
  const auto& kind = expression.kind;
  const bool signed_type = type.front() == 'i';
  const auto limit = mask(type);
  if (kind == "integer-midpoint") {
    const auto value = signed_type
        ? static_cast<Bits>(std::midpoint(signed_value(left, type), signed_value(right, type))) & limit
        : std::midpoint(left, right);
    return integer_literal(value, type);
  }
  if (kind == "integer-try-gcd" || kind == "integer-try-lcm") {
    const auto a = magnitude(left, type), b = magnitude(right, type);
    const auto maximum = signed_type ? limit >> 1 : limit;
    if (kind == "integer-try-lcm" && (a == 0 || b == 0)) return checked_result(expression, true);
    auto value = std::gcd(a, b);
    if (kind == "integer-try-lcm") {
      const auto quotient = a / value;
      if (quotient > maximum / b) return checked_result(expression, false);
      value = quotient * b;
    }
    return value > maximum ? checked_result(expression, false) : checked_result(expression, true, value);
  }
  const bool remainder = kind == "integer-try-rem";
  const auto signed_minimum = Bits(1) << (width(type) - 1);
  if (right == 0 || (!remainder && signed_type && left == signed_minimum && right == limit))
    return checked_result(expression, false);
  return checked_result(expression, true, division(left, right, type, remainder));
}

Expression fold_unary(const Expression& expression, const std::string& type, Bits input) {
  const auto& kind = expression.kind;
  const bool absolute = kind == "integer-try-abs" || kind == "integer-saturating-abs";
  const bool saturating = kind == "integer-saturating-neg" || kind == "integer-saturating-abs";
  const bool signed_type = type.front() == 'i';
  const auto limit = mask(type);
  const auto signed_minimum = Bits(1) << (width(type) - 1);
  const bool unchanged = input == 0 || (absolute && !negative(input, type));
  const bool ok = unchanged || (signed_type && input != signed_minimum);
  const auto value = unchanged ? input : (Bits(0) - input) & limit;
  if (saturating) return integer_literal(ok ? value : signed_type ? limit >> 1 : 0, type);
  return checked_result(expression, ok, value);
}
}

bool constant_integer_operation_builtin(const std::string& name) {
  return !integer_safe_operation(name).empty() || !integer_number_theory_operation(name).empty();
}

bool constant_integer_operation_kind(const std::string& kind) {
  return kind == "integer-try-div" || kind == "integer-try-rem" || kind == "integer-try-neg" ||
      kind == "integer-try-abs" || kind == "integer-saturating-neg" || kind == "integer-saturating-abs" ||
      kind == "integer-midpoint" || kind == "integer-try-gcd" || kind == "integer-try-lcm";
}

Expression fold_integer_operation_constant(const Expression& expression) {
  const auto& first = expression.arguments.front();
  const auto left = literal_bits(first.text, first.type);
  if (expression.arguments.size() == 1) return fold_unary(expression, first.type, left);
  const auto& second = expression.arguments.at(1);
  return fold_binary(expression, first.type, left, literal_bits(second.text, second.type));
}
}
