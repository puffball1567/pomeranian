// @koichiro
#include "constant_tuples.hpp"
#include "constant_aggregates.hpp"
#include "tuple_transform_bounds.hpp"
#include <functional>
#include <stdexcept>

namespace source_frontend {
bool constant_tuple_operation(const std::string& kind) {
  return kind == "tuple-length" || kind == "tuple-to-array" || kind == "tuple-concat" ||
      kind == "tuple-slice" || kind == "tuple-reversed" || kind == "tuple-with";
}

Expression fold_tuple_constant(const Expression& value) {
  const auto& source = value.arguments.at(0);
  if (source.kind != "record-new" && source.kind != "array-new")
    throw std::runtime_error("tuple constant requires a folded positional aggregate");
  const auto& fields = source.arguments;
  if (value.kind == "tuple-length")
    return Expression{"literal", std::to_string(fields.size()), {}, "i64"};
  std::vector<std::reference_wrapper<const Expression>> items;
  if (value.kind == "tuple-concat") {
    for (const auto& piece : value.arguments) {
      if (piece.kind != "record-new" && piece.kind != "array-new")
        throw std::runtime_error("tuple constant concat requires folded aggregate segments");
      for (const auto& item : piece.arguments) items.push_back(std::cref(item));
    }
  } else if (value.kind == "tuple-reversed") {
    for (auto i = fields.size(); i > 0; --i) items.push_back(std::cref(fields.at(i - 1)));
  } else if (value.kind == "tuple-slice") {
    const auto start = tuple_bound(value.arguments.at(1), fields.size(), false);
    const auto end = tuple_bound(value.arguments.at(2), fields.size(), false);
    for (auto i = start; i < end; ++i) items.push_back(std::cref(fields.at(i)));
  } else if (value.kind == "tuple-with") {
    const auto position = tuple_bound(value.arguments.at(1), fields.size(), true);
    for (std::size_t i = 0; i < fields.size(); ++i)
      items.push_back(std::cref(i == position ? value.arguments.at(2) : fields.at(i)));
  } else if (value.kind == "tuple-to-array") {
    for (const auto& item : fields) items.push_back(std::cref(item));
  } else throw std::runtime_error("unsupported tuple constant operation");
  // Build only after references are selected; the shared aggregate budget is
  // charged before each recursive value copy, including repeated string bytes.
  return build_positional_constant(value.type, value.kind != "tuple-to-array", items);
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
