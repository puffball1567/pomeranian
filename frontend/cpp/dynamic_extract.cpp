// @koichiro
#include "dynamic_extract.hpp"
#include "dynamic_arrays.hpp"
#include "scalar_types.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool dynamic_extract_operation(const std::string& kind) {
  return kind == "dynamic-pop" || kind == "dynamic-shift" || kind == "dynamic-remove";
}
std::string dynamic_extract_context(const std::string& expected) {
  if (record_type_name(expected))
    for (const auto& field : record_fields(expected))
      if (field.first == "rest" && !dynamic_array_element(field.second).empty()) return field.second;
  return {};
}
bool check_dynamic_extract(Expression& value) {
  if (!dynamic_extract_operation(value.kind)) return false;
  const auto arity = value.kind == "dynamic-remove" ? 2u : 1u;
  if (value.arguments.size() != arity || !value.type_arguments.empty())
    throw std::runtime_error("array extraction requires an Array and optional remove index without type arguments");
  const auto array = value.arguments.at(0).type;
  const auto element = dynamic_array_element(array);
  if (element.empty()) throw std::runtime_error("array extraction requires Array<T>");
  if (arity == 2 && !integer_type(value.arguments.at(1).type))
    throw std::runtime_error("arrayRemoveAt index must be a fixed-width integer");
  value.type = record_type({{"ok", "bool"}, {"value", element}, {"rest", array}});
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
