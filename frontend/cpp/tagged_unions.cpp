// @koichiro file
// @spatial file
// @initcheck file
#include "tagged_unions.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool union_scalar(const std::string& type) {
  return type == "bool" || (integer_type(type) && !integer_parameter_type(type));
}

std::pair<std::string, std::string> union_members(const std::string& type) {
  if (!type.starts_with("union:")) throw std::runtime_error("union access requires a Union value");
  const auto separator = type.find(':', 6);
  if (separator == std::string::npos) throw std::runtime_error("invalid Union type");
  return {type.substr(6, separator - 6), type.substr(separator + 1)};
}
}

std::string tagged_union_type(const std::string& first, const std::string& second) {
  if (!union_scalar(first) || !union_scalar(second))
    throw std::runtime_error("Union members must be fixed-width integers or boolean");
  return "union:" + first + ":" + second;
}

bool is_tagged_union_type(const std::string& type) { return type.starts_with("union:"); }

bool tagged_union_builtin(const std::string& name) {
  return name == "unionFirst" || name == "unionSecond" || name == "unionIsFirst" ||
         name == "unionReadFirst" || name == "unionReadSecond";
}

void check_tagged_union(Expression& expr, const std::function<void(Expression&, const std::string&)>& check) {
  if (expr.arguments.size() != 1) throw std::runtime_error("Union operations require one value");
  auto& operand = expr.arguments.front();
  if (expr.text == "unionFirst" || expr.text == "unionSecond") {
    if (expr.type_arguments.size() != 2) throw std::runtime_error("Union construction requires two explicit member types");
    const bool first = expr.text == "unionFirst";
    expr.type = tagged_union_type(expr.type_arguments.front(), expr.type_arguments.back());
    const auto& member = first ? expr.type_arguments.front() : expr.type_arguments.back();
    check(operand, member);
    if (operand.type != member) throw std::runtime_error("Union value must match the selected member type");
    expr.kind = first ? "union-first" : "union-second";
  } else {
    if (!expr.type_arguments.empty()) throw std::runtime_error("Union access infers the member types from its operand");
    check(operand, "");
    const auto [first, second] = union_members(operand.type);
    if (expr.text == "unionIsFirst") {
      expr.type = "bool";
      expr.kind = "union-is-first";
    } else {
      const bool read_first = expr.text == "unionReadFirst";
      expr.type = record_type({{"ok", "bool"}, {"value", read_first ? first : second}});
      expr.kind = read_first ? "union-read-first" : "union-read-second";
    }
  }
  expr.text.clear();
  expr.type_arguments.clear();
}
}
