// @koichiro
#include "arrays.hpp"
#include "scalar_types.hpp"
#include "value_ordering.hpp"
#include <stdexcept>

namespace source_frontend {
void check_array_copy(Expression& value) {
  const bool replace = value.kind == "array-with";
  if (value.arguments.size() != (replace ? 3u : 1u))
    throw std::runtime_error("array copy operation argument count mismatch");
  const auto& source = value.arguments.at(0).type;
  const auto element = array_element(source);
  if (element.empty()) throw std::runtime_error("array copy operation requires a fixed array");
  if (value.kind == "array-sorted" && !total_order_value_type(element))
    throw std::runtime_error("toSorted requires totally ordered integer, boolean, string or native enum elements");
  if (replace) {
    check_array_index(source, value.arguments.at(1));
    if (value.arguments.at(2).type != element)
      throw std::runtime_error("withElement replacement must match the array element type");
  }
  value.type = source;
  value.text.clear();
}
}

// @spatial
// @initcheck
