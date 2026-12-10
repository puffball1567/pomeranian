// @koichiro
#include "map_initialization.hpp"
#include "maps.hpp"
#include "map_entries.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
std::string map_constructor_context(const Expression& value) {
  if (value.arguments.size() != 1 || !value.type_arguments.empty())
    throw std::runtime_error("Map entry constructor requires one entry Array");
  const auto shape = map_shape(value.text);
  if (shape.first.empty()) throw std::runtime_error("Map entry constructor requires concrete key/value types");
  return dynamic_array_type(record_type({{"key", shape.first}, {"value", shape.second}}));
}

bool lower_map_constructor(Expression& value) {
  if (value.kind != "map-entry-constructor") return false;
  map_constructor_context(value);
  const auto declared = value.text;
  value.kind = "map-from-entries";
  check_map_entries(value);
  if (value.type != declared)
    throw std::runtime_error("Map entry constructor key/value types must match its declared types");
  return true;
}
}

// @spatial
// @initcheck
