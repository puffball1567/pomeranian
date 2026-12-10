// @koichiro
#include "dynamic_splice.hpp"
#include "dynamic_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
void check_dynamic_splice(Expression& value) {
  if (value.arguments.size() < 3 || value.arguments.size() > 67 || !value.type_arguments.empty())
    throw std::runtime_error("dynamic toSpliced requires an Array, int64 start/delete count and at most 64 inserted values, without type arguments");
  const auto element = dynamic_array_element(value.arguments.at(0).type);
  if (element.empty() || value.arguments.at(1).type != "i64" || value.arguments.at(2).type != "i64")
    throw std::runtime_error("dynamic toSpliced requires Array<T> and int64 positions");
  for (std::size_t i = 3; i < value.arguments.size(); ++i)
    if (value.arguments.at(i).type != element)
      throw std::runtime_error("dynamic toSpliced inserted values must match the element type");
  value.kind = "dynamic-splice";
  value.type = value.arguments.at(0).type;
  value.text.clear();
}
}

// @spatial
// @initcheck
