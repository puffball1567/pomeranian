// @koichiro
#include "floating_neighbors.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
std::string floating_neighbor_operation(const std::string& name) {
  if (name == "copySign") return "copy-sign";
  if (name == "nextAfter") return "next-after";
  if (name == "nextUp") return "next-up";
  if (name == "nextDown") return "next-down";
  return {};
}

void check_floating_neighbor(Expression& expression) {
  const bool binary = expression.text == "copy-sign" || expression.text == "next-after";
  if ((!binary && expression.text != "next-up" && expression.text != "next-down") ||
      !expression.type_arguments.empty() || expression.arguments.size() != (binary ? 2u : 1u))
    throw std::runtime_error("floating neighbor argument count or type arguments mismatch");
  const auto& type = expression.arguments.front().type;
  if (!(floating_type(type) || floating_parameter_type(type)) ||
      (binary && expression.arguments.at(1).type != type))
    throw std::runtime_error("floating neighbors require matching float32/float64 values or floating constraints");
  expression.type = type;
}
}

// @spatial
// @initcheck
