// @koichiro
#include "array_segments.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void check_segment_arity(const Expression& value) {
  const auto maximum = value.kind == "array-windows" ? 3u : 2u;
  if (value.arguments.size() < 2 || value.arguments.size() > maximum || !value.type_arguments.empty())
    throw std::runtime_error("array chunks requires a width; array windows requires a width and optional step, without type arguments");
}
}

bool array_segment_operation(const std::string& kind) {
  return kind == "array-chunks" || kind == "array-windows";
}

std::string array_segment_context(const Expression& value, const std::string& expected) {
  check_segment_arity(value);
  if (value.arguments.front().kind != "array-new") return {};
  const auto row = dynamic_array_element(dynamic_array_result_context(expected, "value"));
  return dynamic_array_element(row).empty() ? std::string{} : row;
}

void check_array_segments(Expression& value) {
  check_segment_arity(value);
  const auto& source = value.arguments.front().type;
  auto element = dynamic_array_element(source);
  if (element.empty()) element = array_element(source);
  if (element.empty() || !generic_copy_value_type(element))
    throw std::runtime_error("array chunks and windows require a fixed or owning array of copyable value elements");
  for (std::size_t i = 1; i < value.arguments.size(); ++i)
    if (!integer_type(value.arguments.at(i).type))
      throw std::runtime_error("array segment width and step must be fixed-width integers");
  value.type = record_type({{"ok", "bool"}, {"value", dynamic_array_type(dynamic_array_type(element))}});
  value.text.clear();
}
}

// @spatial
// @initcheck
