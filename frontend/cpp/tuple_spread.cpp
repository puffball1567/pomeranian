// @koichiro
#include "tuple_spread.hpp"
#include "tuple_types.hpp"
#include "records.hpp"
#include "arrays.hpp"
#include "generic_copy_values.hpp"
#include <stdexcept>

namespace source_frontend {
bool lower_tuple_rest(Expression& value) {
  const auto source = value.arguments.at(0);
  if (!positional_tuple_type(source.type)) return false;
  const auto fields = record_fields(source.type);
  const auto start = std::stoul(value.text);
  if (start > fields.size()) throw std::runtime_error("tuple rest offset exceeds tuple length");
  if (source.kind != "name") throw std::runtime_error("tuple rest requires a snapshot");
  if (!generic_copy_value_type(source.type)) throw std::runtime_error("tuple rest requires provably copyable values");
  Expression result{"record-new", "", {}};
  RecordFields tail;
  for (auto i = start; i < fields.size(); ++i) {
    Expression item{"record-field", fields.at(i).first, {source}};
    item.type = fields.at(i).second;
    const auto name = tuple_field_name(i - start);
    tail.emplace_back(name, item.type);
    result.fields.push_back(name);
    result.arguments.push_back(item);
  }
  result.type = record_type(tail);
  value = result;
  return true;
}

bool lower_tuple_spreads(Expression& value, const std::string& expected,
    const std::function<void(Expression&, const std::string&)>& check) {
  if (value.kind != "array-new" || !positional_tuple_type(expected)) return false;
  bool spread = false;
  for (const auto& argument : value.arguments) if (argument.kind == "array-spread") spread = true;
  if (!spread) return false;
  const auto fields = record_fields(expected);
  std::size_t offset = 0;
  Expression result{"tuple-concat", "", {}};
  result.type = expected;
  for (auto argument : value.arguments) {
    if (argument.kind != "array-spread") {
      if (offset >= fields.size()) throw std::runtime_error("tuple spread exceeds result length");
      check(argument, fields.at(offset).second);
      if (argument.type != fields.at(offset).second) throw std::runtime_error("tuple element type mismatch");
      Expression segment{"record-new", "", {argument}};
      segment.fields.push_back(tuple_field_name(0));
      segment.type = record_type({{tuple_field_name(0), argument.type}});
      result.arguments.push_back(segment);
      ++offset;
      continue;
    }
    if (argument.arguments.size() != 1) throw std::runtime_error("tuple spread requires one operand");
    auto source = argument.arguments.at(0);
    std::string context;
    // A literal has a statically known arity and can inherit heterogeneous types.
    if (source.kind == "array-new") {
      bool nested = false;
      for (const auto& item : source.arguments) if (item.kind == "array-spread") nested = true;
      if (!nested && source.arguments.size() <= fields.size() - offset) {
        RecordFields segment;
        for (std::size_t i = 0; i < source.arguments.size(); ++i)
          segment.emplace_back(tuple_field_name(i), fields.at(offset + i).second);
        context = record_type(segment);
      }
    }
    check(source, context);
    if (!generic_copy_value_type(source.type)) throw std::runtime_error("tuple spread requires provably copyable values");
    std::vector<std::string> elements;
    if (positional_tuple_type(source.type)) {
      for (const auto& field : record_fields(source.type)) elements.push_back(field.second);
    } else {
      const auto element = array_element(source.type);
      if (element.empty()) throw std::runtime_error("tuple spread requires a tuple or fixed array");
      const auto count = std::stoul(source.type.substr(6, source.type.find(':', 6) - 6));
      if (count > 64) throw std::runtime_error("tuple spread exceeds 64 elements");
      elements.assign(count, element);
    }
    if (elements.size() > fields.size() - offset) throw std::runtime_error("tuple spread exceeds result length");
    for (const auto& element : elements) {
      if (element != fields.at(offset).second) throw std::runtime_error("tuple spread element type mismatch");
      ++offset;
    }
    result.arguments.push_back(source);
  }
  if (offset != fields.size()) throw std::runtime_error("tuple spread length does not match result type");
  value = result;
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
