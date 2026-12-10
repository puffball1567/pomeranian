// @koichiro
#include "floating_classification.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
std::string floating_classification_operation(const std::string& name) {
  if (name == "isFinite") return "finite";
  if (name == "isNaN") return "nan";
  if (name == "isInfinite") return "infinite";
  if (name == "signBit") return "negative";
  return {};
}

void check_floating_classification(Expression& expression) {
  if (!expression.type_arguments.empty())
    throw std::runtime_error("floating classification does not accept type arguments");
  if (expression.arguments.size() != 1 || !(floating_type(expression.arguments.at(0).type) || floating_parameter_type(expression.arguments.at(0).type)))
    throw std::runtime_error("floating classification requires one float32/float64 value or floating parameter");
  expression.type = "bool";
}
}

// @spatial
// @initcheck
