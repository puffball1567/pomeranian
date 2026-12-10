// @koichiro
#include "generic_records.hpp"
#include "generic_types.hpp"
#include "generic_callbacks.hpp"
#include "generic_copy_values.hpp"
#include "function_types.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include "maps.hpp"
#include "dynamic_array_elements.hpp"

namespace source_frontend {
bool supported_generic_signature_type(const std::string& type) {
  bool symbolic = false;
  for (const auto& prefix : {"parameter:", "parameter-integer:", "parameter-signed-integer:",
      "parameter-unsigned-integer:", "parameter-number:", "parameter-floating:",
      "parameter-ordered:", "parameter-comparable:"}) {
    if (type.rfind(prefix, 0) == 0) return true;
    symbolic = symbolic || type.find(prefix) != std::string::npos;
  }
  if (!symbolic) return true;
  if (is_function_type(type)) return generic_callback_value_type(type);
  const auto fixed = array_element(type);
  if (!fixed.empty()) return supported_generic_signature_type(fixed);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return supported_generic_signature_type(dynamic);
  const auto map = map_shape(type);
  if (!map.first.empty()) return dynamic_array_value_element(map.second);
  // Field copies need their own recursive proof; equality remains stricter.
  return type.rfind("record:", 0) == 0 && generic_copy_value_type(type);
}
}

// @spatial
// @initcheck
