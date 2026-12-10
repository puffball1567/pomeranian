// @koichiro
#include "generic_copy_values.hpp"
#include "generic_types.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include "maps.hpp"
#include "native_enums.hpp"

namespace source_frontend {
// Copyable records may own containers and function values. Comparability is a
// separate proof and does not follow from this automatic value-storage policy.
bool generic_copy_value_type(const std::string& type) {
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& p : shape.parameters)
      if (!generic_copy_value_type(p)) return false;
    return shape.result == "void" || generic_copy_value_type(shape.result);
  }
  const auto fixed = array_element(type);
  if (!fixed.empty()) return generic_copy_value_type(fixed);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return generic_copy_value_type(dynamic);
  const auto map = map_shape(type);
  if (!map.first.empty()) return generic_copy_value_type(map.second);
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type))
      if (!generic_copy_value_type(field.second)) return false;
    return true;
  }
  return native_enum_type(type) || type == "bool" || type == "string" || numeric_type(type) || complex_type(type) ||
      numeric_parameter_type(type) || type.rfind("parameter-comparable:", 0) == 0 ||
      type.rfind("parameter-ordered:", 0) == 0;
}
}

// @spatial
// @initcheck
