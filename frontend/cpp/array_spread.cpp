// @koichiro
#include "arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
void lower_array_spreads(Expression& value) {
  bool spread = false;
  for (const auto& element : value.arguments) spread = spread || element.kind == "array-spread";
  if (!spread) return;
  std::vector<Expression> pieces;
  Expression segment{"array-new", "", {}, ""};
  for (auto& element : value.arguments) {
    if (element.kind == "array-spread") {
      if (!segment.arguments.empty()) {
        pieces.push_back(std::move(segment));
        segment = Expression{"array-new", "", {}, ""};
      }
      if (element.arguments.size() != 1) throw std::runtime_error("array spread requires one source");
      pieces.push_back(std::move(element.arguments.at(0)));
    } else {
      segment.arguments.push_back(std::move(element));
    }
  }
  if (!segment.arguments.empty()) pieces.push_back(std::move(segment));
  // Concat requires two inputs. The typed empty tail also makes a lone spread
  // an ordinary value-copy operation without re-evaluating its source.
  if (pieces.size() == 1) pieces.push_back(Expression{"array-new", "", {}, ""});
  if (pieces.size() > 64) throw std::runtime_error("array spread exceeds 64 concatenation segments");
  value = Expression{"array-concat", "", std::move(pieces)};
}
}

// @spatial
// @initcheck
