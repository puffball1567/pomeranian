// @koichiro
#include "owned_array_value_access.hpp"
#include "owned_arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool owned_array_value_access_operation(const std::string& kind) {
  return kind == "dynamic-box-index-of" || kind == "dynamic-box-last-index-of" ||
         kind == "dynamic-box-includes" || kind == "dynamic-box-at";
}
void check_owned_array_value_access(Expression& value) {
  const bool access = value.kind == "dynamic-box-at";
  const auto count = value.arguments.size();
  if (!value.type_arguments.empty() || (access ? count != 2 : count != 2 && count != 3))
    throw std::runtime_error("array Box value access argument count or type arguments mismatch");
  const auto payload = owned_array_payload(value.arguments.at(0).type);
  if (payload.empty()) throw std::runtime_error("array Box value access requires Array<Box<T>>");
  if (access) {
    if (!integer_type(value.arguments.at(1).type)) throw std::runtime_error("array Box at requires a fixed-width integer index");
    value.type = record_type({{"ok", "bool"}, {"value", payload}});
  } else {
    if (value.arguments.at(1).type != payload || (count == 3 && value.arguments.at(2).type != "i64"))
      throw std::runtime_error("array Box value search requires a matching payload and optional int64 start");
    value.type = value.kind == "dynamic-box-includes" ? "bool" : "i64";
  }
  value.text.clear();
}
bool lower_owned_array_value_access(Expression& value) {
  if (value.arguments.empty() || owned_array_payload(value.arguments.at(0).type).empty()) return false;
  if (value.kind == "string-find") value.kind = "dynamic-box-index-of";
  else if (value.kind == "string-find-last") value.kind = "dynamic-box-last-index-of";
  else if (value.kind == "string-includes") value.kind = "dynamic-box-includes";
  else if (value.kind == "sequence-at") value.kind = "dynamic-box-at";
  else if (value.kind == "dynamic-read") { value.kind = "dynamic-box-read"; check_owned_array_access(value); return true; }
  else return false;
  check_owned_array_value_access(value);
  return true;
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
