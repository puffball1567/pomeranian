// @koichiro
#include "integer_number_theory.hpp"
#include "scalar_types.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
std::string integer_number_theory_operation(const std::string& name) {
  if (name == "midpoint") return "integer-midpoint";
  if (name == "tryGcd") return "integer-try-gcd";
  if (name == "tryLcm") return "integer-try-lcm";
  return "";
}
void check_integer_number_theory(Expression& value) {
  if ((value.kind != "integer-midpoint" && value.kind != "integer-try-gcd" && value.kind != "integer-try-lcm") ||
      value.arguments.size() != 2 || !value.type_arguments.empty())
    throw std::runtime_error("midpoint/GCD/LCM require two integer operands without type arguments");
  const auto& type = value.arguments.front().type;
  if (!integer_type(type) || type != value.arguments.at(1).type)
    throw std::runtime_error("midpoint/GCD/LCM require matching fixed-width integers or integer constraints");
  value.type = value.kind == "integer-midpoint" ? type : record_type({{"ok", "bool"}, {"value", type}});
  value.text.clear();
}
}

// @spatial
// @initcheck
