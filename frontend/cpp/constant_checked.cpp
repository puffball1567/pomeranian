// @koichiro file
#include "constant_checked.hpp"
#include "constant_integer.hpp"
#include "module_constants.hpp"

namespace source_frontend {
bool constant_checked_kind(const std::string& kind) {
  return kind == "checked-add" || kind == "checked-sub" || kind == "checked-mul";
}
Expression fold_checked_constant(const Expression& expression) {
  using namespace constant_integer;
  const auto& a = expression.arguments.at(0);
  const auto& b = expression.arguments.at(1);
  const auto op = expression.kind == "checked-add" ? "+" : expression.kind == "checked-sub" ? "-" : "*";
  const auto value = fold_module_constant(Expression{"binary", op, {a, b}, a.type});
  const auto left = literal_bits(a.text, a.type), right = literal_bits(b.text, b.type);
  const auto result = literal_bits(value.text, value.type), limit = mask(a.type);
  bool overflow = false;
  if (a.type.front() == 'u') {
    if (expression.kind == "checked-add") overflow = right > limit - left;
    else if (expression.kind == "checked-sub") overflow = right > left;
    else overflow = right != 0 && left > limit / right;
  } else {
    const bool an = negative(left, a.type), bn = negative(right, a.type);
    if (expression.kind == "checked-mul") {
      // Unsigned magnitudes also represent the signed minimum, without
      // negating a signed value or relying on wider implementation extensions.
      const auto am = magnitude(left, a.type), bm = magnitude(right, b.type);
      const auto minimum_magnitude = Bits(1) << (width(a.type) - 1);
      const auto bound = an != bn ? minimum_magnitude : minimum_magnitude - 1;
      overflow = bm != 0 && am > bound / bm;
    } else {
      const bool possible = expression.kind == "checked-add" ? an == bn : an != bn;
      overflow = possible && negative(result, a.type) != an;
    }
  }
  return Expression{"record-new", "", {Expression{"boolean", overflow ? "true" : "false", {}, "bool"}, value},
      expression.type, {"overflow", "value"}};
}
}

// @spatial
// @initcheck
