// @koichiro
#include "floating_math.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool floating_math_name(const std::string& name) {
  return name == "abs" || name == "floor" || name == "ceil" ||
      name == "trunc" || name == "round";
}
void check_floating_math(Expression& expression) {
  if (!expression.type_arguments.empty() || expression.arguments.size() != 1 ||
      !(floating_type(expression.arguments.at(0).type) || floating_parameter_type(expression.arguments.at(0).type)))
    throw std::runtime_error("floating math requires one float32/float64 value or floating parameter and no type arguments");
  expression.type = expression.arguments.at(0).type;
}
}

// @spatial
// @initcheck
