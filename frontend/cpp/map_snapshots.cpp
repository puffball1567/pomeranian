// @koichiro
#include "map_snapshots.hpp"
#include "maps.hpp"
#include "dynamic_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_map_snapshot(Expression& value) {
  if (value.kind != "map-keys" && value.kind != "map-values") return false;
  if (value.arguments.size() != 1 || !value.type_arguments.empty())
    throw std::runtime_error("Map snapshot requires one Map without type arguments");
  const auto shape = map_shape(value.arguments.at(0).type);
  if (shape.first.empty()) throw std::runtime_error("Map snapshot requires Map<K,V>");
  value.type = dynamic_array_type(value.kind == "map-keys" ? shape.first : shape.second);
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
