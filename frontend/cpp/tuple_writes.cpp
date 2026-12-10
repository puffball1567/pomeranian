// @koichiro
#include "tuple_writes.hpp"
#include "arrays.hpp"
#include "records.hpp"

namespace source_frontend {
// Pure fixed-array paths retain their existing lowering. Once a positional
// selector is present, the ordinary mixed-value path preserves every selector
// and lets type checking resolve tuple positions to canonical record fields.
void lower_tuple_index_write(Statement& statement, const std::string& root_type) {
  if (statement.kind != "array-set" && statement.kind != "array-update") return;
  std::vector<Expression> indices{statement.index};
  indices.insert(indices.end(), statement.indices.begin(), statement.indices.end());
  auto type = root_type;
  bool tuple = false;
  for (const auto& index : indices) {
    (void)index;
    if (positional_tuple_type(type)) { tuple = true; break; }
    type = array_element(type);
    if (type.empty()) return;
  }
  if (!tuple) return;
  statement.kind = statement.kind == "array-set" ? "value-set" : "value-update";
  for (const auto& index : indices) {
    ValueStep step;
    step.index = index;
    statement.path.push_back(step);
  }
  statement.index = Expression{};
  statement.indices.clear();
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
