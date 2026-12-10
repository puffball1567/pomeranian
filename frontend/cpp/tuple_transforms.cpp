// @koichiro
#include "tuple_transforms.hpp"
#include "tuple_transform_bounds.hpp"
#include "tuple_types.hpp"
#include "records.hpp"
#include "arrays.hpp"
#include "generic_copy_values.hpp"
#include <algorithm>
#include <stdexcept>

namespace source_frontend {
bool lower_tuple_transform(Expression& value) {
  const auto name = value.text;
  if (name != "slice" && name != "concat" && name != "toReversed" && name != "withElement") return false;
  if (!value.type_arguments.empty()) throw std::runtime_error("tuple transforms do not take type arguments");
  const auto count = value.arguments.size();
  if (name == "slice") {
    if (count < 1 || count > 3) throw std::runtime_error("tuple slice takes zero to two bounds");
    const auto length = record_fields(value.arguments.front().type).size();
    if (count == 1) value.arguments.push_back(Expression{"literal", "0", {}});
    if (count < 3) value.arguments.push_back(Expression{"literal", std::to_string(length), {}});
    value.kind = "tuple-slice";
  } else if (name == "toReversed") {
    if (count != 1) throw std::runtime_error("tuple toReversed takes no arguments");
    value.kind = "tuple-reversed";
  } else if (name == "withElement") {
    if (count != 3) throw std::runtime_error("tuple withElement takes a position and replacement");
    value.kind = "tuple-with";
  } else value.kind = "tuple-concat";
  value.text.clear();
  return true;
}

bool check_tuple_transform(Expression& value) {
  if (value.kind != "tuple-slice" && value.kind != "tuple-reversed" &&
      value.kind != "tuple-with" && value.kind != "tuple-concat") return false;
  if (value.arguments.empty() || !positional_tuple_type(value.arguments.front().type))
    throw std::runtime_error("tuple transform requires a positional tuple receiver");
  if (!generic_copy_value_type(value.arguments.front().type))
    throw std::runtime_error("tuple transform requires provably copyable values");
  const auto fields = record_fields(value.arguments.front().type);
  RecordFields output;
  if (value.kind == "tuple-concat") {
    for (const auto& input : value.arguments) {
      if (!generic_copy_value_type(input.type)) throw std::runtime_error("tuple concat requires provably copyable values");
      if (positional_tuple_type(input.type)) {
        for (const auto& field : record_fields(input.type))
          output.emplace_back(tuple_field_name(output.size()), field.second);
      } else {
        const auto element = array_element(input.type);
        if (element.empty()) throw std::runtime_error("tuple concat requires tuples or fixed arrays");
        const auto count = std::stoul(input.type.substr(6, input.type.find(':', 6) - 6));
        if (count > 64) throw std::runtime_error("tuple concat exceeds 64 positions");
        for (std::size_t i = 0; i < count; ++i) output.emplace_back(tuple_field_name(output.size()), element);
      }
      if (output.size() > 64) throw std::runtime_error("tuple concat exceeds 64 positions");
    }
  } else if (value.kind == "tuple-reversed") {
    for (auto i = fields.size(); i > 0; --i)
      output.emplace_back(tuple_field_name(output.size()), fields.at(i - 1).second);
  } else if (value.kind == "tuple-slice") {
    const auto start = tuple_bound(value.arguments.at(1), fields.size(), false);
    const auto end = std::max(start, tuple_bound(value.arguments.at(2), fields.size(), false));
    for (auto i = start; i < end; ++i) output.emplace_back(tuple_field_name(output.size()), fields.at(i).second);
    value.arguments.at(1) = Expression{"literal", std::to_string(start), {}};
    value.arguments.at(2) = Expression{"literal", std::to_string(end), {}};
  } else {
    const auto position = tuple_bound(value.arguments.at(1), fields.size(), true);
    if (value.arguments.at(2).type != fields.at(position).second) throw std::runtime_error("tuple replacement type mismatch");
    value.arguments.at(1) = Expression{"literal", std::to_string(position), {}};
    output = fields;
  }
  value.type = record_type(output);
  value.text.clear();
  return true;
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
