// @koichiro
#include "constant_bounds.hpp"
#include "constant_intrinsics.hpp"
#include "constant_checked.hpp"
#include "constant_bytes.hpp"
#include "constant_integer_operations.hpp"
#include "constant_integer_alignment.hpp"
#include "constant_integer_conversion.hpp"
#include "constant_floating.hpp"
#include "module_constants.hpp"
#include "scalar_types.hpp"
#include "constant_tuples.hpp"
#include <charconv>
#include <stdexcept>
#include <string_view>

namespace source_frontend {
namespace {
void require_constant(const Expression& value) {
  // Inspect every branch before lazy folding: a dormant call or runtime name
  // must not become a compile-time shape merely because it is unselected.
  constexpr std::string_view supported[] = {
      "literal", "floating-literal", "bit-cast", "float-classify", "typed-constant", "boolean", "unary", "binary", "convert", "select",
      "string-literal", "string-from-integer", "string-parse-integer", "string-len", "string-index", "string-slice",
      "string-concat", "string-replace", "string-replace-all", "string-find", "string-find-last",
      "string-includes", "string-prefix", "string-suffix", "string-equal", "string-not-equal",
      "string-less", "string-less-equal", "string-greater", "string-greater-equal",
      "record-new", "record-merge", "record-field", "array-new", "array-len", "array-index",
      "array-index-of", "array-last-index-of", "array-includes-value", "array-concat",
      "array-flat", "array-repeat", "array-slice", "array-splice", "array-with", "array-reversed", "array-sorted"};
  bool allowed = constant_tuple_operation(value.kind) || constant_intrinsic_kind(value.kind) || constant_checked_kind(value.kind) ||
      constant_byte_kind(value.kind) || constant_integer_operation_kind(value.kind) ||
      constant_integer_alignment_kind(value.kind) || constant_integer_conversion_kind(value.kind) ||
      constant_floating_math_kind(value.kind);
  for (const auto kind : supported) if (value.kind == kind) allowed = true;
  if (!allowed) throw std::runtime_error("array bound requires a pure compile-time expression");
  for (const auto& argument : value.arguments) require_constant(argument);
}
}
Expression constant_shape_value(const Expression& value) {
  require_constant(value);
  return fold_module_constant(value);
}
unsigned constant_bound(Expression& value, unsigned minimum, unsigned maximum) {
  if (!integer_type(value.type)) throw std::runtime_error("array bound requires an integer constant");
  const auto folded = constant_shape_value(value);
  unsigned result = 0;
  const auto parsed = std::from_chars(folded.text.data(), folded.text.data() + folded.text.size(), result);
  if (parsed.ec != std::errc{} || parsed.ptr != folded.text.data() + folded.text.size() ||
      result < minimum || result > maximum)
    throw std::runtime_error("array bound must be in " + std::to_string(minimum) + ".." + std::to_string(maximum));
  value = Expression{"literal", std::to_string(result), {}, "i64"};
  return result;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
