// @koichiro
#include "deferred_snapshots.hpp"
#include "dynamic_array_elements.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include "complex_values.hpp"

namespace source_frontend {
// Share the recursive value-storage policy, including generic copy bounds.
// Capability leaves and excessive nesting reject before a guard is formed.
bool deferred_snapshot_type(const std::string& type, unsigned depth) {
  if (depth > 32) return false;
  if (complex_type(type)) return true;
  const auto fixed = array_element(type);
  if (!fixed.empty()) return deferred_snapshot_type(fixed, depth + 1);
  // Source value classes retain nominal identity until class lowering. Their
  // fields use the same snapshot proof as structural records.
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type))
      if (!deferred_snapshot_type(field.second, depth + 1)) return false;
    return true;
  }
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& parameter : shape.parameters)
      if (!deferred_snapshot_type(parameter, depth + 1)) return false;
    return shape.result == "void" || deferred_snapshot_type(shape.result, depth + 1);
  }
  return dynamic_array_value_element(type, depth);
}
}

// @spatial
// @initcheck
