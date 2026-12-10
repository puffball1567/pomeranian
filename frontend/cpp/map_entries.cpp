// @koichiro
#include "map_entries.hpp"
#include "maps.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_map_entries(Expression& value) {
  if (value.kind != "map-entries" && value.kind != "map-pairs" &&
      value.kind != "map-from-entries" && value.kind != "map-from-pairs") return false;
  if (value.arguments.size() != 1 || !value.type_arguments.empty())
    throw std::runtime_error("Map entries operation requires one operand without type arguments");
  const auto& input = value.arguments.at(0).type;
  if (value.kind == "map-entries" || value.kind == "map-pairs") {
    const auto shape = map_shape(input);
    if (shape.first.empty()) throw std::runtime_error("mapEntries requires a Map");
    const bool paired = value.kind == "map-pairs";
    value.type = dynamic_array_type(record_type({
        {paired ? "item_00" : "key", shape.first},
        {paired ? "item_01" : "value", shape.second}}));
  } else {
    const auto element = dynamic_array_element(input);
    const bool paired = value.kind == "map-from-pairs";
    if (element.rfind("record:", 0) != 0)
      throw std::runtime_error("mapFromEntries requires an Array of {key,value} records");
    const auto fields = record_fields(element);
    if (fields.size() != 2 || fields.at(0).first != (paired ? "item_00" : "key") ||
        fields.at(1).first != (paired ? "item_01" : "value"))
      throw std::runtime_error("Map reconstruction requires exactly matching entry fields or two tuple elements");
    value.type = map_type(fields.at(0).second, fields.at(1).second);
  }
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
