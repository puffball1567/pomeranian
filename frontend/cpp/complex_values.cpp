// @koichiro
#include "complex_values.hpp"
#include <stdexcept>

namespace source_frontend {
bool complex_type(const std::string& type) { return type == "c64" || type == "c128"; }
std::string complex_component(const std::string& type) {
  return type == "c64" ? "f32" : type == "c128" ? "f64" : "";
}
void check_complex_operation(Expression& expression) {
  if (expression.kind == "complex-new") {
    const auto component = complex_component(expression.type);
    if (component.empty() || expression.arguments.size() != 2 ||
        expression.arguments.at(0).type != component || expression.arguments.at(1).type != component)
      throw std::runtime_error("complex construction requires two matching floating components");
  } else {
    if (expression.arguments.size() != 1 || !complex_type(expression.arguments.at(0).type))
      throw std::runtime_error("real/imag requires one complex value");
    expression.type = complex_component(expression.arguments.at(0).type);
  }
  expression.text.clear();
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
