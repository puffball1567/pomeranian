// @koichiro
#include "dynamic_insert.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool dynamic_insert_operation(const std::string& kind) {
  return kind == "dynamic-insert" || kind == "dynamic-insert-all";
}

std::string dynamic_insert_context(const Expression& value, std::size_t index,
                                   const std::string& expected) {
  if (index == 0 && value.arguments.front().kind == "array-new")
    return dynamic_array_result_context(expected, "value");
  if (index < 2) return {};
  const auto element = dynamic_array_element(value.arguments.front().type);
  if (value.kind == "dynamic-insert") return element;
  if (index != 2) return {};
  return dynamic_array_segment_context(value.arguments.at(index), element);
}

void check_dynamic_insert(Expression& value) {
  const bool segment = value.kind == "dynamic-insert-all";
  if (segment && (value.arguments.size() != 3 || !value.type_arguments.empty()))
    throw std::runtime_error("arrayInsertAllAt requires an Array, an index and one array segment without type arguments");
  if (!segment && (value.arguments.size() < 3 || value.arguments.size() > 66 || !value.type_arguments.empty()))
    throw std::runtime_error("arrayInsertAt requires an Array, an index and 1..64 items without type arguments");
  const auto& array = value.arguments.front().type;
  const auto element = dynamic_array_element(array);
  if (element.empty() || !generic_copy_value_type(element))
    throw std::runtime_error("arrayInsertAt requires an Array<T> with copyable value elements");
  if (!integer_type(value.arguments.at(1).type))
    throw std::runtime_error("arrayInsertAt index must be a fixed-width integer");
  if (segment) {
    const auto& items = value.arguments.at(2).type;
    if (array_element(items) != element && dynamic_array_element(items) != element)
      throw std::runtime_error("arrayInsertAllAt segment must be an array of the same element type");
  } else {
    for (std::size_t i = 2; i < value.arguments.size(); ++i)
      if (value.arguments.at(i).type != element)
        throw std::runtime_error("arrayInsertAt item type must match the Array element type");
  }
  value.type = record_type({{"ok", "bool"}, {"value", array}});
  value.text.clear();
}
}

// @spatial
// @initcheck
