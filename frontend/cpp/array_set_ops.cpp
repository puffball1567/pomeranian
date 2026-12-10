// @koichiro
#include "array_set_ops.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void check_set_arity(const Expression& value) {
  if (!value.type_arguments.empty()) throw std::runtime_error("array set operations do not accept type arguments");
  const auto arity = value.kind == "array-distinct" ? 1u : 2u;
  if (value.arguments.size() != arity) throw std::runtime_error("array distinct takes one array; union, intersection and difference take two arrays");
}

std::string set_element(const std::string& type) {
  auto element = dynamic_array_element(type);
  return element.empty() ? array_element(type) : element;
}
}

bool array_set_operation(const std::string& kind) {
  return kind == "array-distinct" || kind == "array-union" || kind == "array-intersection" || kind == "array-difference";
}

std::string array_set_context(const Expression& value, std::size_t index, const std::string& expected) {
  check_set_arity(value);
  if (value.arguments.at(index).kind != "array-new") return {};
  if (index == 0) return dynamic_array_element(expected).empty() ? std::string{} : expected;
  const auto element = set_element(value.arguments.front().type);
  return element.empty() ? std::string{} : dynamic_array_type(element);
}

void check_array_set_operation(Expression& value) {
  check_set_arity(value);
  const auto element = set_element(value.arguments.front().type);
  if (element.empty() || !map_key_type(element))
    throw std::runtime_error("array set operations require integer, boolean, string or native enum elements supported as Map keys");
  if (value.arguments.size() == 2 && set_element(value.arguments.at(1).type) != element)
    throw std::runtime_error("array set operations require arrays with the same element type");
  value.type = dynamic_array_type(element);
  value.text.clear();
}
}

// @spatial
// @initcheck
