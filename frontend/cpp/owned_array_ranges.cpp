// @koichiro
#include "owned_array_ranges.hpp"
#include "owned_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
bool owned_array_range_operation(const std::string& kind) {
  return kind == "dynamic-box-fill" || kind == "dynamic-box-copy-within" ||
         kind == "dynamic-box-reverse";
}
void check_owned_array_range(Expression& value) {
  const auto count = value.arguments.size();
  const bool fill = value.kind == "dynamic-box-fill";
  const bool reverse = value.kind == "dynamic-box-reverse";
  if (!value.type_arguments.empty() || (reverse ? count != 1 : count < (fill ? 2u : 3u) || count > 4))
    throw std::runtime_error("array Box range operation argument count or type arguments mismatch");
  const auto payload = owned_array_payload(value.arguments.at(0).type);
  if (payload.empty()) throw std::runtime_error("array Box range operation requires Array<Box<T>>");
  if (fill && value.arguments.at(1).type != payload)
    throw std::runtime_error("array Box fill value must match the payload type");
  for (std::size_t i = fill ? 2u : 1u; i < count; ++i)
    if (value.arguments.at(i).type != "i64")
      throw std::runtime_error("array Box range positions must be int64");
  value.type = "i64";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
