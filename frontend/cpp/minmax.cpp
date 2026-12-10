// @koichiro
#include "minmax.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include <stdexcept>

namespace source_frontend {
void check_minmax(Expression& expression, const std::string& expected) {
  if (expression.arguments.empty()) throw std::runtime_error("min/max requires at least one argument");
  if (!expression.type_arguments.empty()) throw std::runtime_error("min/max does not accept type arguments");
  std::string common;
  bool floating_literal = false;
  for (const auto& argument : expression.arguments) {
    if (argument.kind == "literal") continue;
    if (argument.kind == "floating-literal") { floating_literal = true; continue; }
    if (!numeric_type(argument.type) && !numeric_parameter_type(argument.type)) throw std::runtime_error("min/max requires numeric arguments");
    if (!common.empty() && common != argument.type) throw std::runtime_error("min/max argument type mismatch");
    common = argument.type;
  }
  if (common.empty()) common = numeric_type(expected) ? expected : floating_literal ? "f64" : "i64";
  for (auto& argument : expression.arguments) {
    if (numeric_parameter_type(common) && (argument.kind == "literal" || argument.kind == "floating-literal"))
      throw std::runtime_error("generic min/max requires typed operands; untyped literals cannot use an unresolved type");
    if ((argument.kind == "literal" || argument.kind == "floating-literal") && floating_type(common)) {
      check_floating_literal(argument.text, common);
      argument.kind = "floating-literal";
      argument.type = common;
    } else if (argument.kind == "floating-literal") {
      throw std::runtime_error("min/max cannot implicitly mix typed integer and floating values");
    } else if (argument.kind == "literal") {
      check_integer_literal(argument.text, common);
      argument.type = common;
    }
  }
  expression.type = common;
}
}

// @spatial
// @initcheck
