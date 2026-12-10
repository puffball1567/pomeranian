// @koichiro
#include "owned_array_layout.hpp"
#include "owned_arrays.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
namespace source_frontend {
bool owned_array_layout_operation(const std::string& op) {
  return op == "dynamic-box-swap" || op == "dynamic-box-move" ||
    op == "dynamic-box-clear" || op == "dynamic-box-truncate";
}
void check_owned_array_layout(Expression& value) {
  const auto arity = value.kind == "dynamic-box-clear" ? 1u : value.kind == "dynamic-box-truncate" ? 2u : 3u;
  if (!value.type_arguments.empty() || value.arguments.size() != arity)
    throw std::runtime_error("array Box layout operation argument count or type arguments mismatch");
  if (owned_array_payload(value.arguments.at(0).type).empty())
    throw std::runtime_error("array Box layout operation requires Array<Box<T>>");
  for (std::size_t i = 1; i < value.arguments.size(); ++i)
    if (!integer_type(value.arguments.at(i).type))
      throw std::runtime_error("array Box layout positions require fixed-width integers");
  value.type = value.kind == "dynamic-box-clear" ? "i64" : "bool";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
