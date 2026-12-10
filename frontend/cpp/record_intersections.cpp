// @koichiro
#include "record_intersections.hpp"
#include "records.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "function_types.hpp"
#include "maps.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "owned_values.hpp"
#include <map>
#include <stdexcept>

namespace source_frontend {
namespace {
bool copyable_structural_type(const std::string& type) {
  if (type.rfind("parameter", 0) == 0) return false;
  if (type == "bool" || type == "string" || numeric_type(type) || complex_type(type)) return true;
  const auto fixed = array_element(type);
  if (!fixed.empty()) return copyable_structural_type(fixed);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return copyable_structural_type(dynamic);
  if (type.rfind("record:", 0) == 0) {
    if (owned_record_type(type)) return false;
    for (const auto& field : record_fields(type)) if (!copyable_structural_type(field.second)) return false;
    return true;
  }
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& p : shape.parameters) if (!copyable_structural_type(p)) return false;
    return shape.result == "void" || copyable_structural_type(shape.result);
  }
  return !map_shape(type).first.empty();
}
}
std::string intersect_record_types(const std::string& left, const std::string& right) {
  if (left.rfind("record:", 0) != 0 || right.rfind("record:", 0) != 0 ||
      !copyable_structural_type(left) || !copyable_structural_type(right))
    throw std::runtime_error("record intersections require concrete copyable structural records");
  std::map<std::string, std::string> merged;
  for (const auto& record : {left, right}) for (const auto& field : record_fields(record)) {
    const auto inserted = merged.emplace(field.first, field.second);
    if (!inserted.second && inserted.first->second != field.second)
      throw std::runtime_error("conflicting intersection member type: " + field.first);
    if (merged.size() > 64) throw std::runtime_error("record intersection exceeds 64 fields");
  }
  return record_type(RecordFields(merged.begin(), merged.end()));
}
}

// @spatial
// @initcheck
