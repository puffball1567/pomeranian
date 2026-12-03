// @kenbi
#include "layout_queries.hpp"
#include "native_enums.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include <stdexcept>

namespace source_frontend {
unsigned bit_cast_width(const std::string& type) {
  // A constraint proves numeric kind, not a fixed representation width.
  if (numeric_parameter_type(type))
    throw std::runtime_error("representation width requires a concrete numeric type");
  if (integer_type(type)) return static_cast<unsigned>(std::stoul(type.substr(1))) / 8;
  if (floating_type(type)) return type == "f32" ? 4 : 8;
  if (array_element(type) == "u8") {
    const auto count = std::stoul(type.substr(6, type.find(':', 6) - 6));
    if (count == 1 || count == 2 || count == 4 || count == 8) return static_cast<unsigned>(count);
  }
  return 0;
}
void check_layout_path(std::string type, const std::vector<std::string>& fields) {
  if (fields.empty()) throw std::runtime_error("offsetOf requires a field path");
  for (const auto& field : fields) {
    if (!record_type_name(type)) throw std::runtime_error("offsetOf path requires record fields");
    type = record_field_type(type, field);
  }
}
bool layout_value_type(const std::string& type) {
  if (native_enum_type(type) || type == "bool" || numeric_type(type) || numeric_parameter_type(type)) return true;
  const auto element = array_element(type);
  if (!element.empty()) return layout_value_type(element);
  if (!record_type_name(type)) return false;
  for (const auto& field : record_fields(type))
    if (!layout_value_type(field.second)) return false;
  return true;
}
}

// @spatial
// @initcheck
