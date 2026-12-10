// @koichiro
#include "rest_inference.hpp"
#include "dynamic_arrays.hpp"
#include "arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
std::string infer_rest_array_type(Expression& array,
    const std::function<void(Expression&)>& check) {
  for (auto& segment : array.arguments) {
    const bool spread = segment.kind == "array-spread";
    if (spread && segment.arguments.size() != 1)
      throw std::runtime_error("rest spread requires one source");
    auto& value = spread ? segment.arguments.front() : segment;
    // Empty literal spreads provide no type evidence. They receive the type
    // selected by another argument without changing runtime evaluation order.
    if (spread && value.kind == "array-new") {
      if (value.arguments.empty()) continue;
      return infer_rest_array_type(value, check);
    }
    check(value);
    auto element = spread ? dynamic_array_element(value.type) : value.type;
    if (spread && element.empty()) element = array_element(value.type);
    if (spread && element.empty())
      throw std::runtime_error("rest spread requires a fixed array or Array value");
    const auto type = dynamic_array_type(element);
    // The surrounding array checker consumes this wrapper exactly once. In
    // particular, calls with captures must not be lowered a second time.
    value = Expression{"checked-value", "", {std::move(value)}};
    return type;
  }
  throw std::runtime_error("generic rest element cannot be inferred; specify type arguments explicitly");
}
}

// @spatial
// @initcheck
