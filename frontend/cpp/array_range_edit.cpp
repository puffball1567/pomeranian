// @koichiro
#include "array_range_edit.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
std::string range_element(const std::string& type) {
  const auto fixed = array_element(type);
  return fixed.empty() ? dynamic_array_element(type) : fixed;
}
}

bool array_range_edit_operation(const std::string& kind) {
  return kind == "array-fill-range" || kind == "array-copy-within";
}

std::string array_range_edit_context(const Expression& value, std::size_t operand,
                                     const std::string& expected) {
  if (operand == 0) return expected;
  if (operand == 1 && value.kind == "array-fill-range")
    return range_element(value.arguments.front().type);
  return "i64";
}

void check_array_range_edit(Expression& value) {
  const bool fill = value.kind == "array-fill-range";
  const auto count = value.arguments.size();
  if (count < (fill ? 2u : 3u) || count > 4 || !value.type_arguments.empty())
    throw std::runtime_error(fill ? "toFilled requires an array, value and optional start/end"
                                  : "toCopiedWithin requires an array, target/start and optional end");
  const auto& array = value.arguments.front().type;
  const auto element = range_element(array);
  if (element.empty() || !generic_copy_value_type(element))
    throw std::runtime_error("array range editing requires copyable fixed or owning array elements");
  if (fill && value.arguments.at(1).type != element)
    throw std::runtime_error("toFilled value must match the array element type");
  for (std::size_t i = fill ? 2 : 1; i < count; ++i)
    if (value.arguments.at(i).type != "i64")
      throw std::runtime_error("array range positions must be int64");
  value.type = array;
  value.text.clear();
}
}

// @spatial
// @initcheck
