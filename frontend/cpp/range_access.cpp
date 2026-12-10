// @koichiro
#include "range_access.hpp"
#include "dynamic_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
bool lower_range_access(Expression& value) {
  if (value.kind != "range-index") return false;
  if (value.arguments.size() != 2) throw std::runtime_error("invalid internal range access");
  const auto element = dynamic_array_element(value.arguments.at(0).type);
  if (element.empty()) {
    value.kind = "array-index";
    return false;
  }
  // Only range lowering creates this marker. Its cursor is guarded by the
  // immutable snapshot length; retain checked access rather than raw indexing.
  value.kind = "dynamic-read";
  check_dynamic_array(value, "");
  value = Expression{"record-field", "value", {value}, element};
  return true;
}
}

// @spatial
// @initcheck
