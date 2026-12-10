// @koichiro
#include "class_static_getters.hpp"
#include <stdexcept>

namespace source_frontend {
void check_class_static_qualifier(const Expression& reference, const checking::Scope& scope,
                                  const checking::Signatures& signatures) {
  if (reference.fields.empty()) return;
  const auto& name = reference.fields.front();
  const auto global = signatures.find(name);
  if (scope.count(name) || (global != signatures.end() && global->second.global_constant))
    throw std::runtime_error("class qualifier conflicts with a runtime binding: " + name);
}
bool lower_class_static_access(Expression& expression, const checking::Scope& scope,
                               const checking::Signatures& signatures) {
  // Never reinterpret a runtime binding as a type-only class qualifier,
  // including indirect/optional calls before their callee is checked.
  const Expression* reference = expression.kind == "class-static-reference" ? &expression : nullptr;
  if ((expression.kind == "indirect-call" || expression.kind == "optional-call") &&
      !expression.arguments.empty() && expression.arguments.front().kind == "class-static-reference")
    reference = &expression.arguments.front();
  if (reference) check_class_static_qualifier(*reference, scope, signatures);
  if (expression.kind == "class-static-reference") {
    expression.fields.clear();
    const auto found = signatures.find(expression.text);
    if (found != signatures.end() && found->second.class_static_getter) {
      if (!found->second.parameters.empty() || found->second.result == "void")
        throw std::runtime_error("static class getter requires a value result and no parameters");
      expression.kind = "call";
    } else expression.kind = "name";
    return true;
  }
  if (expression.kind != "indirect-call" || expression.arguments.empty() ||
      expression.arguments.front().kind != "class-static-reference") return false;
  const auto target = expression.arguments.front().text;
  const auto found = signatures.find(target);
  // Getter-produced function values retain ordinary indirect-call rules,
  // including exact arity and one-time callee evaluation before arguments.
  if (found != signatures.end() && found->second.class_static_getter) return false;
  expression.kind = "call";
  expression.text = target;
  expression.type_arguments = expression.arguments.front().type_arguments;
  expression.arguments.erase(expression.arguments.begin());
  return true;
}
}

// @spatial
// @initcheck
// @koichiro
