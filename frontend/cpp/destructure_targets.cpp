// @koichiro
#include "destructure_targets.hpp"
#include <algorithm>
#include <stdexcept>

namespace source_frontend {
Statement lower_destructure_target(const Expression& target, Expression value) {
  Statement write;
  write.kind = "value-set";
  write.value = value;
  Expression root = target;
  while (root.kind == "record-field" || root.kind == "array-index") {
    if (write.path.size() == 32) throw std::runtime_error("value write path exceeds 32 selectors");
    ValueStep step;
    if (root.kind == "record-field") step.field = root.text;
    else step.index = root.arguments.at(1);
    write.path.push_back(step);
    // Copy through a separate value before replacing a containing aggregate.
    const auto parent = root.arguments.at(0);
    root = parent;
  }
  if (root.kind != "name" || write.path.empty())
    throw std::runtime_error("destructuring assignment requires a variable-rooted target");
  write.name = root.text;
  std::reverse(write.path.begin(), write.path.end());
  return write;
}
}

// @spatial
// @initcheck
