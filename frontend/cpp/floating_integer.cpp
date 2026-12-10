// @koichiro
#include "floating_integer.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
void check_floating_integer(Expression& expression) {
  if (!integer_type(expression.type) || expression.arguments.size() != 1 ||
      !(floating_type(expression.arguments.at(0).type) || floating_parameter_type(expression.arguments.at(0).type)))
    throw std::runtime_error("tryInteger requires an integer target and one floating value with sufficient constraints");
  expression.type = record_type({{"ok", "bool"}, {"value", expression.type}});
}
}

// @spatial
// @initcheck
