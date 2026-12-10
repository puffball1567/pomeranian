// @koichiro file
// @spatial
// @initcheck
#include "constant_floating.hpp"
#include "constant_floating_values.hpp"
#include <cmath>
#include <limits>
#include <stdexcept>

namespace source_frontend {
namespace {
template<class T> Expression fold_math(const Expression& expression) {
  using constant_floating::read;
  using constant_floating::store;
  const T value = read<T>(expression.arguments.at(0));
  const auto& op = expression.text;
  if (op == "abs") return store(std::fabs(value));
  if (op == "floor") return store(std::floor(value));
  if (op == "ceil") return store(std::ceil(value));
  if (op == "trunc") return store(std::trunc(value));
  if (op == "round") return store(std::round(value));
  if (op == "copy-sign") return store(std::copysign(value, read<T>(expression.arguments.at(1))));
  if (op == "next-after") return store(std::nextafter(value, read<T>(expression.arguments.at(1))));
  constexpr T infinity = std::numeric_limits<T>::infinity();
  if (op == "next-up") return store(std::nextafter(value, infinity));
  if (op == "next-down") return store(std::nextafter(value, -infinity));
  throw std::runtime_error("unsupported floating constant operation: " + op);
}
}

bool constant_floating_math_kind(const std::string& kind) {
  return kind == "float-math" || kind == "float-neighbor";
}

Expression fold_floating_math_constant(const Expression& value) {
  return value.type == "f32" ? fold_math<float>(value) : fold_math<double>(value);
}
}
