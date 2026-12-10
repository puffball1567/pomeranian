// @koichiro
#include "tuple_transform_bounds.hpp"
#include "scalar_types.hpp"
#include "constant_bounds.hpp"
#include <charconv>
#include <cstdint>
#include <stdexcept>

namespace source_frontend {
std::size_t tuple_bound(const Expression& expression, std::size_t length, bool strict) {
  const auto value = constant_shape_value(expression);
  if ((value.kind != "literal" && value.kind != "typed-constant") ||
      !integer_type(value.type) || value.text.empty())
    throw std::runtime_error("tuple transforms require constant integer positions");
  const bool negative = value.text.front() == '-';
  const auto* begin = value.text.data() + (negative ? 1 : 0);
  std::uint64_t magnitude = 0;
  const auto parsed = std::from_chars(begin, value.text.data() + value.text.size(), magnitude);
  if (parsed.ec != std::errc{} || parsed.ptr != value.text.data() + value.text.size())
    throw std::runtime_error("invalid tuple transform position");
  if (magnitude > length) {
    if (strict) throw std::runtime_error("tuple replacement position is out of range");
    return negative ? 0 : length;
  }
  const auto position = negative && magnitude != 0 ? length - magnitude : magnitude;
  if (strict && position >= length) throw std::runtime_error("tuple replacement position is out of range");
  return static_cast<std::size_t>(position);
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
