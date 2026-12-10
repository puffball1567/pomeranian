// @koichiro
#include "owned_array_comparison.hpp"
#include "owned_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
bool owned_array_comparison_operation(const std::string& kind) {
  return kind == "dynamic-box-equal" || kind == "dynamic-box-starts-with" ||
         kind == "dynamic-box-ends-with";
}
void check_owned_array_comparison(Expression& value) {
  if (!value.type_arguments.empty() || value.arguments.size() != 2)
    throw std::runtime_error("array Box comparison requires two arrays without type arguments");
  if (owned_array_payload(value.arguments.at(0).type).empty() ||
      value.arguments.at(0).type != value.arguments.at(1).type)
    throw std::runtime_error("array Box comparison requires matching Array<Box<T>> payload types");
  value.type = "bool";
  value.text.clear();
}
bool lower_owned_array_comparison(Expression& value) {
  if (value.arguments.empty() || owned_array_payload(value.arguments.at(0).type).empty()) return false;
  if (value.kind == "string-prefix") value.kind = "dynamic-box-starts-with";
  else if (value.kind == "string-suffix") value.kind = "dynamic-box-ends-with";
  else return false;
  check_owned_array_comparison(value);
  return true;
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
