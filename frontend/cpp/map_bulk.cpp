// @koichiro
#include "map_bulk.hpp"
#include "maps.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_map_bulk(Expression& value) {
  if (value.kind != "map-from-arrays" && value.kind != "map-merge") return false;
  if (value.arguments.size() != 2 || !value.type_arguments.empty())
    throw std::runtime_error("Map bulk operation requires two operands without type arguments");
  const auto& first = value.arguments.at(0).type;
  const auto& second = value.arguments.at(1).type;
  if (value.kind == "map-merge") {
    if (map_shape(first).first.empty() || first != second)
      throw std::runtime_error("mapMerge requires two Maps of the same concrete type");
    value.type = first;
  } else {
    const auto key = dynamic_array_element(first);
    const auto item = dynamic_array_element(second);
    if (key.empty() || item.empty())
      throw std::runtime_error("mapFromArrays requires concrete key and value Arrays");
    value.type = record_type({{"ok", "bool"}, {"value", map_type(key, item)}});
  }
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
