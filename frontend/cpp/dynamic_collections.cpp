// @koichiro
#include "dynamic_collections.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_concat.hpp"
#include "dynamic_splice.hpp"
#include "scalar_types.hpp"
#include "generic_types.hpp"
#include "value_ordering.hpp"
#include <stdexcept>

namespace source_frontend {
bool lower_dynamic_collection(Expression& value) {
  if (lower_dynamic_concat(value)) return true;
  if (value.arguments.empty() || dynamic_array_element(value.arguments.at(0).type).empty()) return false;
  const auto element = dynamic_array_element(value.arguments.at(0).type);
  if (value.kind == "array-splice") {
    check_dynamic_splice(value);
    return true;
  }
  if (value.kind == "record-field" && value.text == "length") {
    value.kind = "dynamic-len";
    check_dynamic_array(value, "");
    return true;
  }
  if (value.kind == "array-reversed") value.kind = "dynamic-reversed";
  else if (value.kind == "array-sorted") value.kind = "dynamic-sorted";
  else if (value.kind == "array-slice") value.kind = "dynamic-slice";
  else if (value.kind == "string-find") value.kind = "dynamic-index-of";
  else if (value.kind == "string-find-last") value.kind = "dynamic-last-index-of";
  else if (value.kind == "string-includes") value.kind = "dynamic-includes";
  else return false;
  if (!value.type_arguments.empty()) throw std::runtime_error("dynamic collection builtins do not accept type arguments");
  const auto count = value.arguments.size();
  if (value.kind == "dynamic-reversed" || value.kind == "dynamic-sorted") {
    if (count != 1) throw std::runtime_error("array copy requires one Array");
    if (value.kind == "dynamic-sorted" && !total_order_value_type(element))
      throw std::runtime_error("default dynamic sort requires totally ordered integer, boolean, string or native enum elements");
    value.type = value.arguments.at(0).type;
  } else if (value.kind == "dynamic-slice") {
    if (count < 1 || count > 3) throw std::runtime_error("dynamic slice requires an Array and optional int64 start/end");
    for (std::size_t i = 1; i < count; ++i)
      if (value.arguments.at(i).type != "i64") throw std::runtime_error("dynamic slice positions must be int64");
    value.type = value.arguments.at(0).type;
  } else {
    if (!satisfies_generic_constraint(element, "comparable"))
      throw std::runtime_error("dynamic value search requires recursively comparable elements; use a predicate for other copyable values");
    if ((count != 2 && count != 3) || value.arguments.at(1).type != element)
      throw std::runtime_error("dynamic search requires an Array, matching value and optional int64 start");
    if (count == 3 && value.arguments.at(2).type != "i64") throw std::runtime_error("dynamic search start must be int64");
    value.type = value.kind == "dynamic-includes" ? "bool" : "i64";
  }
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
