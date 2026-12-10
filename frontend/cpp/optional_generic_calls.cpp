#include "optional_generic_calls.hpp"
#include "generic_function_values.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
bool lower_optional_generic_call(Expression& expression, const Scope& scope,
    Signatures& signatures, const CheckOverloadArgument& check_expression) {
  if (expression.kind != "optional-call" || expression.resolved_target || expression.arguments.empty()) return false;
  const auto callee = expression.arguments.front();
  auto target = callee.text;
  auto types = callee.type_arguments;
  bool environment = callee.kind == "local-function-ref";
  if (callee.kind == "name") {
    const auto found = scope.find(callee.text);
    if (found != scope.end()) {
      const auto& binding = found->second;
      if (!binding.constant || !binding.initialized) return false;
      if (!callee.type_arguments.empty())
        throw std::runtime_error("local function values do not accept type arguments");
      environment = !binding.capture_target.empty() && binding.direct_bound_target;
      target = environment ? binding.capture_target : binding.default_target;
      types = binding.callable_type_arguments;
    }
  } else if (!environment && callee.kind != "class-static-reference") return false;
  const auto found = signatures.find(target);
  if (found == signatures.end() || found->second.type_parameters.empty() ||
      found->second.global_constant || found->second.class_static_getter ||
      (found->second.value_method && !environment)) return false;
  if (found->second.rest_parameter)
    throw std::runtime_error("generic optional calls require a fixed parameter list");
  if (environment) lower_immediate_captures(expression, scope, signatures);
  Expression call{"call", target, {expression.arguments.begin() + 1, expression.arguments.end()}};
  call.type_arguments = std::move(types);
  call.resolved_target = true;
  check_expression(call, "");
  Expression reference{"name", call.text, {}};
  reference.type_arguments = call.type_arguments;
  // This checks copyability, ownership and the complete selected signature.
  // It also keeps a saved identity independent of later source-name shadows.
  specialize_function_reference(reference, signatures.at(call.text), "");
  call.arguments.insert(call.arguments.begin(), std::move(reference));
  for (auto& argument : call.arguments) {
    Expression checked{"checked-value", "", {}, argument.type};
    checked.arguments.push_back(std::move(argument));
    argument = std::move(checked);
  }
  expression.arguments = std::move(call.arguments);
  expression.resolved_target = true;
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
