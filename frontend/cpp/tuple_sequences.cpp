// @koichiro
#include "tuple_sequences.hpp"
#include "tuple_transforms.hpp"
#include "records.hpp"
#include "arrays.hpp"
#include "generic_copy_values.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
Expression tuple_array(Expression source, const std::string& requested) {
  if (!positional_tuple_type(source.type)) throw std::runtime_error("toArray requires a positional tuple");
  const auto fields = record_fields(source.type);
  auto element = requested;
  if (element.empty()) {
    if (fields.empty()) throw std::runtime_error("empty tuple conversion requires an element type");
    element = fields.front().second;
  }
  if (!generic_copy_value_type(element)) throw std::runtime_error("tuple conversion requires provably copyable values");
  for (const auto& field : fields)
    if (field.second != element) throw std::runtime_error("tuple conversion requires identical element types");
  Expression result{"tuple-to-array", "", {std::move(source)}};
  result.type = array_type(std::to_string(fields.size()), element);
  return result;
}

bool lower_tuple_method(Expression& value) {
  if (value.text != "toArray") return lower_tuple_transform(value);
  if (value.arguments.size() != 1 || value.type_arguments.size() > 1)
    throw std::runtime_error("tuple toArray takes no value arguments and at most one element type");
  const auto element = value.type_arguments.empty() ? "" : value.type_arguments.front();
  value = tuple_array(value.arguments.front(), element);
  return true;
}

bool check_tuple_sequence(Expression& value) {
  if (value.kind != "tuple-length" && value.kind != "tuple-to-array") return false;
  if (value.arguments.size() != 1 || !value.type_arguments.empty() ||
      !positional_tuple_type(value.arguments.front().type))
    throw std::runtime_error("tuple operation requires one tuple without type arguments");
  if (value.kind == "tuple-length") value.type = "i64";
  else {
    const auto element = array_element(value.type);
    if (element.empty()) throw std::runtime_error("tuple conversion requires a fixed array result");
    value = tuple_array(value.arguments.front(), element);
  }
  value.text.clear();
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
