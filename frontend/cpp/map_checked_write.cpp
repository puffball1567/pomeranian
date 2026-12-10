// @koichiro
#include "map_checked_write.hpp"
#include "maps.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_map_checked_write(Expression& value) {
  const bool exchange = value.kind == "map-exchange";
  if (!exchange && value.kind != "map-insert-if-absent" && value.kind != "map-replace") return false;
  if (value.arguments.size() != 3 || !value.type_arguments.empty())
    throw std::runtime_error("checked Map write requires a Map, a key and a value without type arguments");
  const auto& table = value.arguments.front().type;
  const auto shape = map_shape(table);
  if (shape.first.empty()) throw std::runtime_error("checked Map write requires Map<K,V>");
  if (shape.first != value.arguments.at(1).type) throw std::runtime_error("Map key type mismatch");
  if (shape.second != value.arguments.at(2).type) throw std::runtime_error("Map value type mismatch");
  value.type = exchange ? record_type({{"ok", "bool"}, {"previous", shape.second}, {"value", table}})
                        : record_type({{"ok", "bool"}, {"value", table}});
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
