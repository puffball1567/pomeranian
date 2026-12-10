// @koichiro
#include "owned_array_splice.hpp"
#include "owned_arrays.hpp"
#include "owned_values.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
void check_owned_array_splice(Expression& value) {
  if (!value.type_arguments.empty() || value.arguments.size() < 2)
    throw std::runtime_error("array Box splice requires a start and no explicit type arguments");
  const auto& input = value.arguments.at(0).type;
  const auto payload = owned_array_payload(input);
  if (payload.empty()) throw std::runtime_error("array Box splice requires Array<Box<T>>");
  for (std::size_t i = 1; i < value.arguments.size(); ++i) {
    const auto expected = i < 3 ? "i64" : owned_value_type(payload);
    if (value.arguments.at(i).type != expected)
      throw std::runtime_error("array Box splice requires int64 positions and matching Box<T> insertions");
  }
  value.type = record_type({{"ok", "bool"}, {"removed", input}});
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
