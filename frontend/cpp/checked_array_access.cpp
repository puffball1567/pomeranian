// @koichiro
#include "checked_array_access.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "generic_copy_values.hpp"
#include <stdexcept>

namespace source_frontend {
std::string checked_array_access_context(const Expression& value, const std::string& expected) {
  if (!record_type_name(expected)) return {};
  const auto result = record_field_type(expected, "value");
  if (value.kind == "dynamic-write") return result;
  if (value.kind == "dynamic-read" && !result.empty() && !value.arguments.empty() &&
      value.arguments.at(0).kind == "array-new")
    return array_type(std::to_string(value.arguments.at(0).arguments.size()), result);
  return {};
}
bool lower_checked_array_access(Expression& value) {
  if ((value.kind != "dynamic-read" && value.kind != "dynamic-write") || value.arguments.empty()) return false;
  const auto source = value.arguments.at(0).type;
  const auto element = array_element(source);
  if (element.empty()) return false;
  const bool write = value.kind == "dynamic-write";
  if (value.arguments.size() != (write ? 3u : 2u) || !value.type_arguments.empty())
    throw std::runtime_error("checked fixed access requires an array, integer index and optional replacement without type arguments");
  if (!integer_type(value.arguments.at(1).type)) throw std::runtime_error("checked fixed index must be a fixed-width integer");
  if (!generic_copy_value_type(element)) throw std::runtime_error("checked fixed access requires provably copyable value elements");
  if (write && value.arguments.at(2).type != element) throw std::runtime_error("checked fixed replacement must match the element type");
  value.type = record_type({{"ok", "bool"}, {"value", write ? source : element}});
  value.kind = write ? "array-write" : "array-read";
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
