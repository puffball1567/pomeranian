// @koichiro
#include "layout_queries.hpp"
#include "native_enums.hpp"
#include "native_unions.hpp"
#include "native_structs.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include <charconv>
#include <stdexcept>

namespace source_frontend {
unsigned bit_cast_width(const std::string& type) {
  // A constraint proves numeric kind, not a fixed representation width.
  if (numeric_parameter_type(type))
    throw std::runtime_error("representation width requires a concrete numeric type");
  if (type == "bool") return 1;
  if (integer_type(type)) return static_cast<unsigned>(std::stoul(type.substr(1))) / 8;
  if (floating_type(type)) return type == "f32" ? 4 : 8;
  if (array_element(type) == "u8") {
    const auto count = std::stoul(type.substr(6, type.find(':', 6) - 6));
    if (count == 1 || count == 2 || count == 4 || count == 8) return static_cast<unsigned>(count);
  }
  return 0;
}
void check_layout_path(std::string type, const std::vector<std::string>& fields) {
  if (fields.empty()) throw std::runtime_error("offsetOf requires a field or array index path");
  for (const auto& selector : fields) {
    const auto first_index = selector.find('[');
    const auto field = selector.substr(0, first_index);
    const bool native_member = !field.empty() && native_struct_type(type);
    if (!field.empty()) {
      if (native_union_type(type)) {
        type = native_union_field(type, field);
      } else if (native_member) {
        type = native_struct_field(type, field);
      } else {
        if (!record_type_name(type)) throw std::runtime_error("offsetOf path requires record or union members");
        type = record_field_type(type, field);
      }
    }
    for (auto start = first_index; start != std::string::npos;) {
      const auto element = array_element(type);
      if (element.empty())
        throw std::runtime_error(native_member ? "offsetOf indices require a native struct array member dimension"
                                              : "offsetOf indices require a fixed array dimension");
      const auto end = selector.find(']', start);
      unsigned index = 0;
      if (end == std::string::npos) throw std::runtime_error("invalid offsetOf array index");
      const auto parsed = std::from_chars(selector.data() + start + 1, selector.data() + end, index);
      const auto extent = std::stoul(type.substr(6, type.find(':', 6) - 6));
      if (parsed.ec != std::errc{} || parsed.ptr != selector.data() + end || index >= extent)
        throw std::runtime_error("offsetOf array index out of bounds");
      type = element;
      start = selector.find('[', end + 1);
    }
  }
}
bool layout_value_type(const std::string& type) {
  if (native_enum_type(type) || native_union_type(type) || native_struct_type(type) ||
      type == "bool" || numeric_type(type) || numeric_parameter_type(type)) return true;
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
