// @koichiro
#include "owned_array_insert.hpp"
#include "owned_arrays.hpp"
#include "owned_values.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
namespace source_frontend {
bool owned_array_insert_operation(const std::string& op) {
  return op == "dynamic-box-push" || op == "dynamic-box-insert";
}
void check_owned_array_insert(Expression& value) {
  const bool indexed = value.kind == "dynamic-box-insert";
  if (!value.type_arguments.empty() || value.arguments.size() != (indexed ? 3u : 2u))
    throw std::runtime_error("array Box insertion argument count or type arguments mismatch");
  const auto payload = owned_array_payload(value.arguments.at(0).type);
  if (payload.empty() || value.arguments.back().type != owned_value_type(payload) ||
      (indexed && !integer_type(value.arguments.at(1).type)))
    throw std::runtime_error("array Box insertion requires Array<Box<T>>, an integer position when indexed and a matching Box<T>");
  value.type = "bool";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
