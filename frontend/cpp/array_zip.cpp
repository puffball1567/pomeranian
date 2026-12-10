// @koichiro
#include "array_zip.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "records.hpp"
#include "tuple_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void check_zip_arity(const Expression& value) {
  if (!value.type_arguments.empty()) throw std::runtime_error("array zip operations do not accept type arguments");
  const auto expected = value.kind == "array-unzip" ? 1u : 2u;
  if (value.arguments.size() != expected) throw std::runtime_error("unzip requires one array; zip and zipExact require two arrays");
}

std::string zip_element(const std::string& type) {
  auto element = dynamic_array_element(type);
  if (element.empty()) element = array_element(type);
  return element;
}

std::string zip_pair(const std::string& left, const std::string& right) {
  return record_type({{tuple_field_name(0), left}, {tuple_field_name(1), right}});
}

RecordFields pair_elements(const std::string& type) {
  if (!positional_tuple_type(type)) return {};
  auto fields = record_fields(type);
  return fields.size() == 2 ? fields : RecordFields{};
}
}

bool array_zip_operation(const std::string& kind) {
  return kind == "array-zip" || kind == "array-zip-exact" || kind == "array-unzip";
}

std::string array_zip_context(const Expression& value, std::size_t index, const std::string& expected) {
  check_zip_arity(value);
  if (value.arguments.at(index).kind != "array-new") return {};
  if (value.kind == "array-unzip") {
    const auto left = dynamic_array_element(dynamic_array_result_context(expected, "left"));
    const auto right = dynamic_array_element(dynamic_array_result_context(expected, "right"));
    return left.empty() || right.empty() ? std::string{} : dynamic_array_type(zip_pair(left, right));
  }
  const auto result = value.kind == "array-zip-exact" ? dynamic_array_result_context(expected, "value") : expected;
  const auto elements = pair_elements(dynamic_array_element(result));
  return elements.empty() ? std::string{} : dynamic_array_type(elements.at(index).second);
}

void check_array_zip(Expression& value) {
  check_zip_arity(value);
  const auto left = zip_element(value.arguments.front().type);
  if (value.kind == "array-unzip") {
    const auto fields = pair_elements(left);
    if (fields.empty() || !generic_copy_value_type(left))
      throw std::runtime_error("unzip requires a fixed or owning array of copyable positional pairs");
    value.type = record_type({{"left", dynamic_array_type(fields.at(0).second)},
        {"right", dynamic_array_type(fields.at(1).second)}});
  } else {
    const auto right = zip_element(value.arguments.at(1).type);
    if (left.empty() || right.empty() || !generic_copy_value_type(left) || !generic_copy_value_type(right))
      throw std::runtime_error("zip requires fixed or owning arrays of copyable value elements");
    const auto pairs = dynamic_array_type(zip_pair(left, right));
    value.type = value.kind == "array-zip-exact" ? record_type({{"ok", "bool"}, {"value", pairs}}) : pairs;
  }
  value.text.clear();
}
}

// @spatial
// @initcheck
