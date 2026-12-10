// @koichiro
#include "checked_arithmetic.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool checked_arithmetic_name(const std::string& name) {
  return name == "checkedAdd" || name == "checkedSub" || name == "checkedMul";
}
bool saturating_arithmetic_name(const std::string& name) {
  return name == "saturatingAdd" || name == "saturatingSub" || name == "saturatingMul";
}
void check_saturating_arithmetic(Expression& expression) {
  if (expression.arguments.size() != 2 || !integer_type(expression.arguments.at(0).type) ||
      expression.arguments.at(0).type != expression.arguments.at(1).type)
    throw std::runtime_error("saturating arithmetic requires two integers of the same type");
  expression.type = expression.arguments.at(0).type;
  expression.text.clear();
}
void check_checked_arithmetic(Expression& expression) {
  if (expression.arguments.size() != 2 || !integer_type(expression.arguments.at(0).type) ||
      expression.arguments.at(0).type != expression.arguments.at(1).type)
    throw std::runtime_error("checked arithmetic requires two integers of the same type");
  expression.type = record_type({{"overflow", "bool"}, {"value", expression.arguments.at(0).type}});
  expression.text.clear();
}
}

// @spatial
// @initcheck
