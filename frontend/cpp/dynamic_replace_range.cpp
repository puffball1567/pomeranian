// @koichiro
#include "dynamic_replace_range.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void check_replacement_arity(const Expression& value) {
  if (value.arguments.size() != 4 || !value.type_arguments.empty())
    throw std::runtime_error("array range replacement requires an Array, a start, a count and one segment without type arguments");
}

std::string replacement_element(const std::string& array) {
  const auto element = dynamic_array_element(array);
  if (element.empty() || !generic_copy_value_type(element))
    throw std::runtime_error("array range replacement requires an Array<T> with copyable value elements");
  return element;
}
}

bool dynamic_replace_range_operation(const std::string& kind) {
  return kind == "dynamic-replace-range" || kind == "dynamic-exchange-range";
}

std::string dynamic_replace_range_context(const Expression& value, std::size_t index,
                                          const std::string& expected) {
  if (index == 0) {
    check_replacement_arity(value);
    return dynamic_array_result_context(expected, value.kind == "dynamic-exchange-range" ? "rest" : "value");
  }
  if (index == 3)
    return dynamic_array_segment_context(value.arguments.at(index), replacement_element(value.arguments.front().type));
  return {};
}

void check_dynamic_replace_range(Expression& value) {
  check_replacement_arity(value);
  const auto& array = value.arguments.front().type;
  const auto element = replacement_element(array);
  if (!integer_type(value.arguments.at(1).type) || !integer_type(value.arguments.at(2).type))
    throw std::runtime_error("array range replacement start and count must be fixed-width integers");
  const auto& segment = value.arguments.at(3).type;
  if (array_element(segment) != element && dynamic_array_element(segment) != element)
    throw std::runtime_error("array range replacement segment must be an array of the same element type");
  value.type = value.kind == "dynamic-exchange-range"
    ? record_type({{"ok", "bool"}, {"rest", array}, {"value", array}})
    : record_type({{"ok", "bool"}, {"value", array}});
  value.text.clear();
}
}

// @spatial
// @initcheck
