// @koichiro
#include "arrays.hpp"
#include "constant_bounds.hpp"
#include <stdexcept>

namespace source_frontend {
void check_array_build(Expression& value) {
  const bool repeat = value.kind == "array-repeat";
  if (value.arguments.size() != (repeat ? 2u : 3u)) throw std::runtime_error("array builder argument count mismatch");
  const auto first = constant_bound(value.arguments.at(1), 0, 4096);
  if (repeat) {
    value.type = array_type(std::to_string(first), value.arguments.at(0).type);
  } else {
    const auto& source = value.arguments.at(0).type;
    const auto element = array_element(source);
    if (element.empty()) throw std::runtime_error("slice requires a fixed array");
    const auto last = constant_bound(value.arguments.at(2), 0, 4096);
    const auto length = std::stoul(source.substr(6, source.find(':', 6) - 6));
    if (first > last || last > length) throw std::runtime_error("slice requires 0 <= start <= end <= length");
    value.type = array_type(std::to_string(last - first), element);
  }
  value.text.clear();
}
}

// @spatial
// @initcheck
