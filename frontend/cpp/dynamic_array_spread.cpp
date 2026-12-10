// @koichiro
#include "dynamic_arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool lower_dynamic_array_spreads(Expression& value, const std::string& expected) {
  bool has_spread = false;
  for (const auto& element : value.arguments)
    has_spread = has_spread || element.kind == "array-spread";
  if (!has_spread) return false;

  std::vector<Expression> pieces;
  std::vector<Expression> segment;
  const auto flush_segment = [&]() {
    if (segment.empty()) return;
    pieces.push_back(Expression{"dynamic-new", "", std::move(segment)});
    segment.clear();
  };
  for (const auto& element : value.arguments) {
    if (element.kind != "array-spread") {
      segment.push_back(element);
      continue;
    }
    flush_segment();
    if (element.arguments.size() != 1)
      throw std::runtime_error("dynamic array spread requires one source");
    pieces.push_back(element.arguments.front());
  }
  flush_segment();
  // A lone spread still produces an independent Array value.
  if (pieces.size() == 1) pieces.push_back(Expression{"dynamic-new", "", {}});
  if (pieces.size() > 64)
    throw std::runtime_error("dynamic array spread exceeds 64 segments");

  value = Expression{"dynamic-concat", "", std::move(pieces)};
  value.type = expected;
  return true;
}
}

// @spatial
// @initcheck
