// @koichiro
#include "value_ordering.hpp"
#include "scalar_types.hpp"
#include "native_enums.hpp"

namespace source_frontend {
bool total_order_value_type(const std::string& type) {
  return integer_type(type) || type == "bool" || type == "string" || native_enum_type(type);
}
}

// @koichiro
// @spatial
// @initcheck
