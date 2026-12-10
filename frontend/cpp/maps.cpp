// @koichiro
#include "maps.hpp"
#include "map_snapshots.hpp"
#include "map_bulk.hpp"
#include "map_checked_write.hpp"
#include "map_entries.hpp"
#include "map_selection.hpp"
#include "dynamic_array_elements.hpp"
#include "dynamic_arrays.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include <stdexcept>

namespace source_frontend {
void check_map(Expression& value) {
  if (check_map_snapshot(value)) return;
  if (check_map_bulk(value)) return;
  if (check_map_checked_write(value)) return;
  if (check_map_entries(value)) return;
  if (map_selection_operation(value.kind)) {
    check_map_selection(value);
    return;
  }
  if (value.kind == "map-new") {
    const auto shape = map_shape(value.text);
    if (!value.arguments.empty() || shape.first.empty()) throw std::runtime_error("new Map<K,V>() requires no arguments");
    value.type = map_type(shape.first, shape.second);
  } else {
    const bool fallback = value.kind == "map-get-or";
    const bool take = value.kind == "map-take";
    const bool clear = value.kind == "map-clear";
    if (fallback && !value.type_arguments.empty())
      throw std::runtime_error("mapGetOr does not accept explicit type arguments");
    if ((take || clear) && !value.type_arguments.empty())
      throw std::runtime_error("Map editing does not accept explicit type arguments");
    const auto count = value.kind == "map-len" || clear ? 1u : (value.kind == "map-set" || fallback) ? 3u : 2u;
    if (value.arguments.size() != count) throw std::runtime_error("Map operation argument count mismatch");
    const auto shape = map_shape(value.arguments.at(0).type);
    if (shape.first.empty()) throw std::runtime_error("Map operation requires Map<K,V>");
    if (count > 1 && value.arguments.at(1).type != shape.first) throw std::runtime_error("Map key type mismatch");
    if (count == 3 && value.arguments.at(2).type != shape.second) throw std::runtime_error("Map value type mismatch");
    if (value.kind == "map-len") value.type = "i64";
    else if (value.kind == "map-has") value.type = "bool";
    else if (value.kind == "map-get") value.type = record_type({{"ok", "bool"}, {"value", shape.second}});
    else if (take) value.type = record_type({{"ok", "bool"}, {"value", shape.second}, {"rest", value.arguments.front().type}});
    else if (fallback) value.type = shape.second;
    else value.type = value.arguments.at(0).type;
  }
  value.text.clear();
}
namespace {
bool uses_type(const std::string& type) {
  if (!map_shape(type).first.empty()) return true;
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return uses_type(dynamic);
  if (!array_element(type).empty()) return uses_type(array_element(type));
  if (record_type_name(type))
    for (const auto& field : record_fields(type)) if (uses_type(field.second)) return true;
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    if (uses_type(shape.result)) return true;
    for (const auto& p : shape.parameters) if (uses_type(p)) return true;
  }
  return false;
}
bool uses_expression(const Expression& e) {
  if (uses_type(e.type)) return true;
  for (const auto& type : e.type_arguments) if (uses_type(type)) return true;
  for (const auto& a : e.arguments) if (uses_expression(a)) return true;
  return false;
}
bool uses_body(const std::vector<Statement>& body) {
  for (const auto& s : body) {
    if (uses_type(s.type) || uses_expression(s.value) || uses_expression(s.index) || uses_body(s.body) || uses_body(s.alternative)) return true;
    for (const auto& i : s.indices) if (uses_expression(i)) return true;
    for (const auto& p : s.path) if (uses_expression(p.index)) return true;
    for (const auto& c : s.cases) if (uses_expression(c.value) || uses_body(c.body)) return true;
  }
  return false;
}
}
bool functions_use_maps(const std::vector<Function>& functions) {
  for (const auto& f : functions) {
    if (uses_type(f.result_type) || uses_body(f.body)) return true;
    for (const auto& p : f.parameters) if (uses_type(p.type) || uses_expression(p.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
