// @koichiro
#include "dynamic_array_elements.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "dynamic_arrays.hpp"
#include "function_types.hpp"
#include "maps.hpp"
#include "native_enums.hpp"

namespace source_frontend {
// Stored values recursively own their containers and capture-free function
// values. Symbolic leaves require copy bounds; capabilities remain excluded.
bool dynamic_array_value_element(const std::string& type, unsigned depth) {
  if (depth > 32) return false;
  if (numeric_parameter_type(type) || type.rfind("parameter-comparable:", 0) == 0 ||
      type.rfind("parameter-ordered:", 0) == 0) return true;
  if (type.rfind("parameter", 0) == 0) return false;
  if (native_enum_type(type) || numeric_type(type) || type == "bool" || type == "string") return true;
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return dynamic_array_value_element(dynamic, depth + 1);
  const auto map = map_shape(type);
  if (!map.first.empty())
    return map_key_type(map.first) &&
        dynamic_array_value_element(map.second, depth + 1);
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& p : shape.parameters)
      if (!dynamic_array_value_element(p, depth + 1)) return false;
    return shape.result == "void" || dynamic_array_value_element(shape.result, depth + 1);
  }
  const auto element = array_element(type);
  if (!element.empty()) return dynamic_array_value_element(element, depth + 1);
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type))
      if (!dynamic_array_value_element(field.second, depth + 1)) return false;
    return true;
  }
  return false;
}
}

// @spatial
// @initcheck
