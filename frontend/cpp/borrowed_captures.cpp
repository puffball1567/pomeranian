// @koichiro
#include "borrowed_captures.hpp"
#include <stdexcept>

namespace source_frontend::checking {
bool borrowed_capture_signature(const Signature& signature) {
  for (const auto& parameter : signature.parameters)
    if (parameter.no_consume) return true;
  return false;
}

bool lower_borrowed_capture_call(Expression& expression, const Scope& scope,
                                 Signatures& signatures) {
  if ((expression.kind != "indirect-call" && expression.kind != "optional-call") ||
      expression.resolved_target || expression.arguments.empty()) return false;
  const auto callee = expression.arguments.front();
  std::string target;
  if (callee.kind == "local-function-ref") {
    bool borrowed = false;
    for (const auto& dependency : callee.arguments) {
      const auto found = scope.find(dependency.text);
      borrowed = borrowed || (found != scope.end() &&
          !found->second.borrowed_capture_indices.empty());
    }
    if (!borrowed) return false;
    target = callee.text;
    lower_immediate_captures(expression, scope, signatures);
    expression.type_arguments = expression.arguments.front().type_arguments;
  } else if (callee.kind == "name") {
    const auto found = scope.find(callee.text);
    if (found == scope.end() || found->second.borrowed_capture_indices.empty()) return false;
    const auto& binding = found->second;
    if (!binding.constant || !binding.initialized || !binding.direct_bound_target ||
        binding.capture_target.empty())
      throw std::runtime_error("borrowed callable requires an initialized immutable identity");
    if (!callee.type_arguments.empty())
      throw std::runtime_error("local function values do not accept type arguments");
    target = binding.capture_target;
    expression.type_arguments = binding.callable_type_arguments;
    expression.arguments.insert(expression.arguments.begin() + 1,
        binding.capture_arguments.begin(), binding.capture_arguments.end());
  } else return false;
  expression.arguments.erase(expression.arguments.begin());
  expression.text = target;
  expression.kind = "call";
  expression.resolved_target = true;
  return true;
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
