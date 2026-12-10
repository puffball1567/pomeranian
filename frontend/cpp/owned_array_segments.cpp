// @koichiro
#include "owned_array_segments.hpp"
#include "owned_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
bool owned_array_segment_operation(const std::string& kind) {
  return kind == "dynamic-box-extract-range" || kind == "dynamic-box-erase-range" ||
         kind == "dynamic-box-rotate-at";
}
void check_owned_array_segment(Expression& value) {
  const bool rotate = value.kind == "dynamic-box-rotate-at";
  const auto count = value.arguments.size();
  if (!value.type_arguments.empty() || count < 2 || count > (rotate ? 2u : 3u))
    throw std::runtime_error("array Box segment argument count or type arguments mismatch");
  const auto& input = value.arguments.at(0).type;
  if (owned_array_payload(input).empty())
    throw std::runtime_error("array Box segment requires Array<Box<T>>");
  for (std::size_t i = 1; i < count; ++i)
    if (value.arguments.at(i).type != "i64")
      throw std::runtime_error("array Box segment positions must be int64");
  value.type = value.kind == "dynamic-box-extract-range" ? input : "i64";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
