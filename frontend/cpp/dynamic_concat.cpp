// @koichiro
#include "dynamic_concat.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_array_elements.hpp"
#include "arrays.hpp"
#include <stdexcept>

namespace source_frontend {
void check_dynamic_concat(Expression& value) {
  if (value.arguments.size() < 2 || value.arguments.size() > 64 || !value.type_arguments.empty())
    throw std::runtime_error("dynamic concat requires 2..64 fixed/dynamic arrays without type arguments");
  std::string element;
  bool fixed = false;
  for (const auto& argument : value.arguments) {
    auto current = dynamic_array_element(argument.type);
    if (current.empty()) {
      current = array_element(argument.type);
      fixed = true;
    }
    if (current.empty()) throw std::runtime_error("dynamic concat requires fixed or dynamic arrays");
    if (element.empty()) element = current;
    else if (current != element) throw std::runtime_error("dynamic concat array element type mismatch");
  }
  if (fixed && !dynamic_array_value_element(element))
    throw std::runtime_error("dynamic concat requires provably copyable value elements");
  value.type = dynamic_array_type(element);
  value.text.clear();
}
bool lower_dynamic_concat(Expression& value) {
  if (value.kind != "array-concat") return false;
  bool owning = false;
  for (const auto& argument : value.arguments)
    owning = owning || !dynamic_array_element(argument.type).empty();
  if (!owning) return false;
  value.kind = "dynamic-concat";
  check_dynamic_concat(value);
  return true;
}
}

// @spatial
// @initcheck
