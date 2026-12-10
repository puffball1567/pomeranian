// @koichiro
#include "copied_data.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "arrays.hpp"
#include "records.hpp"

namespace source_frontend {
bool copied_data_type(const std::string& type) {
  if (type == "bool" || floating_type(type) || (integer_type(type) && !integer_parameter_type(type))) return true;
  if (const auto element = array_element(type); !element.empty()) return copied_data_type(element);
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type)) if (!copied_data_type(field.second)) return false;
    return true;
  }
  return false;
}
}

// @spatial
// @initcheck
