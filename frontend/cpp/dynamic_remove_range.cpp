// @koichiro
#include "dynamic_remove_range.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool dynamic_remove_range_operation(const std::string& kind) {
  return kind == "dynamic-extract-range" || kind == "dynamic-erase-range";
}

std::string dynamic_remove_range_context(const Expression& value, const std::string& expected) {
  return dynamic_array_result_context(expected, value.kind == "dynamic-extract-range" ? "rest" : "value");
}

void check_dynamic_remove_range(Expression& value) {
  if (value.arguments.size() != 3 || !value.type_arguments.empty())
    throw std::runtime_error("array range removal requires an Array, a start and a count without type arguments");
  const auto& array = value.arguments.front().type;
  const auto element = dynamic_array_element(array);
  if (element.empty() || !generic_copy_value_type(element))
    throw std::runtime_error("array range removal requires an Array<T> with copyable value elements");
  if (!integer_type(value.arguments.at(1).type) || !integer_type(value.arguments.at(2).type))
    throw std::runtime_error("array range removal start and count must be fixed-width integers");
  value.type = value.kind == "dynamic-extract-range"
    ? record_type({{"ok", "bool"}, {"rest", array}, {"value", array}})
    : record_type({{"ok", "bool"}, {"value", array}});
  value.text.clear();
}
}

// @spatial
// @initcheck
