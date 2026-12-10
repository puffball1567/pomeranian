// @koichiro
#include "arrays.hpp"
#include "constant_bounds.hpp"
#include <stdexcept>

namespace source_frontend {
void check_array_splice(Expression& value) {
  if (value.arguments.size() < 3 || value.arguments.size() > 67)
    throw std::runtime_error("toSpliced requires an array, start, delete count and at most 64 inserted values");
  const auto& source = value.arguments.at(0).type;
  const auto element = array_element(source);
  if (element.empty()) throw std::runtime_error("toSpliced requires a fixed array");
  const auto length = std::stoul(source.substr(6, source.find(':', 6) - 6));
  const auto first = constant_bound(value.arguments.at(1), 0, 4096);
  const auto removed = constant_bound(value.arguments.at(2), 0, 4096);
  if (first > length || removed > length - first)
    throw std::runtime_error("toSpliced requires 0 <= start <= start + delete count <= length");
  for (std::size_t i = 3; i < value.arguments.size(); ++i)
    if (value.arguments.at(i).type != element)
      throw std::runtime_error("toSpliced inserted values must match the array element type");
  value.type = array_type(std::to_string(length - removed + value.arguments.size() - 3), element);
  value.text.clear();
}
}

// @spatial
// @initcheck
