// @koichiro
#include "owned_array_find.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool owned_array_find_fallback(const std::string& kind) {
  return kind == "dynamic-box-find-or" || kind == "dynamic-box-find-last-or";
}
bool owned_array_find_operation(const std::string& kind) {
  return kind == "dynamic-box-find" || kind == "dynamic-box-find-last" ||
         owned_array_find_fallback(kind);
}
void check_owned_array_find_result(Expression& value, const std::string& payload) {
  if (owned_array_find_fallback(value.kind)) {
    if (value.arguments.at(2).type != payload)
      throw std::runtime_error("array Box find fallback must match the payload type");
    value.type = payload;
  } else {
    value.type = record_type({{"ok", "bool"}, {"value", payload}});
  }
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
