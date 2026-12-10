// @koichiro
#include "map_selection.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include <stdexcept>

namespace source_frontend {
bool map_selection_operation(const std::string& kind) {
  return kind == "map-pick" || kind == "map-omit";
}

std::string map_selection_key_context(const Expression& value) {
  const auto& keys = value.arguments.at(1);
  if (keys.kind != "array-new") return {};
  const auto key = map_shape(value.arguments.front().type).first;
  if (key.empty()) return {};
  for (const auto& item : keys.arguments)
    if (item.kind == "array-spread") return dynamic_array_type(key);
  return array_type(std::to_string(keys.arguments.size()), key);
}

void check_map_selection(Expression& value) {
  if (value.arguments.size() != 2 || !value.type_arguments.empty())
    throw std::runtime_error("Map selection requires a Map and one key array without type arguments");
  const auto& table = value.arguments.front().type;
  const auto key = map_shape(table).first;
  if (key.empty()) throw std::runtime_error("Map selection requires Map<K,V>");
  const auto& keys = value.arguments.at(1).type;
  if (array_element(keys) != key && dynamic_array_element(keys) != key)
    throw std::runtime_error("Map selection requires an array of exactly the Map key type");
  value.type = table;
  value.text.clear();
}
}

// @spatial
// @initcheck
