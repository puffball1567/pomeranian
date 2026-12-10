// @koichiro
#include "arrays.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool array_find_kind(const std::string& kind) {
  return kind == "array-find" || kind == "array-findLast" ||
         kind == "array-findOr" || kind == "array-findLastOr";
}
void check_array_find_result(Expression& value, const std::string& element) {
  if (value.kind == "array-findOr" || value.kind == "array-findLastOr") {
    if (value.arguments.at(2).type != element)
      throw std::runtime_error("array find fallback must match the element type");
    value.type = element;
  } else {
    value.type = record_type({{"ok", "bool"}, {"value", element}});
  }
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
