// @koichiro
#include "callable_defaults.hpp"
#include "generic_function_values.hpp"
#include "owning_bound_methods.hpp"
#include <stdexcept>

namespace source_frontend::checking {
void copy_callable_default_alias(const Statement& declaration, Scope& scope) {
  if (declaration.kind != "const" || declaration.value.kind != "name") return;
  const auto found = scope.find(declaration.value.text);
  if (found == scope.end() || found->second.default_target.empty()) return;
  const auto original = found->second;
  if (!original.initialized) throw std::runtime_error("default callable alias used before initialization");
  auto& binding = scope.at(declaration.name);
  binding.default_target = original.default_target;
  binding.callable_type_arguments = original.callable_type_arguments;
}

void retain_callable_defaults(const Statement& declaration, Scope& scope, const Signatures& signatures) {
  if (declaration.kind != "const" || declaration.value.kind != "function-ref") return;
  auto& binding = scope.at(declaration.name);
  if (!binding.capture_target.empty()) return;
  const auto found = signatures.find(declaration.value.text);
  if (found == signatures.end() || !has_default_parameters(found->second.parameters)) return;
  // The immutable initializer has already resolved a checked function value.
  // Defaults belong to this declaration, not to arbitrary runtime pointers.
  binding.default_target = declaration.value.text;
  binding.callable_type_arguments = declaration.value.type_arguments;
}

bool lower_default_indirect_call(Expression& expression, const Scope& scope, Signatures& signatures) {
  if (expression.kind != "indirect-call" || expression.arguments.empty()) return false;
  const auto callee = expression.arguments.front();
  std::string target;
  bool saved_rest = false;
  bool saved_owner = false;
  auto type_arguments = callee.type_arguments;
  if (callee.kind == "local-function-ref") target = callee.text;
  else if (callee.kind == "name") {
    const auto found = scope.find(callee.text);
    if (found == scope.end()) target = callee.text;
    else {
      const auto& binding = found->second;
      target = binding.capture_target.empty() ? binding.default_target : binding.capture_target;
      if (target.empty()) return false;
      if (!callee.type_arguments.empty()) throw std::runtime_error("local function values do not accept type arguments");
      if (!binding.initialized) throw std::runtime_error("default callable used before initialization");
      type_arguments = binding.callable_type_arguments;
      saved_rest = binding.direct_bound_target && !binding.capture_target.empty() &&
          signatures.at(binding.capture_target).rest_parameter;
      saved_owner = binding.constant && binding.direct_bound_target &&
          !binding.capture_target.empty() &&
          owning_bound_method(signatures.at(binding.capture_target));
    }
  } else return false;
  const auto found = signatures.find(target);
  if (found == signatures.end()) return false;
  const bool immediate_rest = callee.kind == "local-function-ref" && found->second.rest_parameter;
  if (!saved_rest && !saved_owner && !immediate_rest && (found->second.rest_parameter ||
      !has_default_parameters(found->second.parameters))) return false;
  // Capture snapshots remain before explicit arguments. Pure default aliases
  // have no runtime environment; their immutable function identity is enough.
  // Saved rest methods use ordinary checking to pack the visible arguments
  // after restoring the frozen receiver and concrete generic arguments.
  if (saved_rest || saved_owner) {
    const auto& binding = scope.at(callee.text);
    expression.arguments.insert(expression.arguments.begin() + 1,
        binding.capture_arguments.begin(), binding.capture_arguments.end());
  } else lower_immediate_captures(expression, scope, signatures);
  if (immediate_rest)
    specialize_function_reference(expression.arguments.front(), signatures.at(target), "");
  expression.kind = "call";
  expression.text = target;
  expression.type_arguments = type_arguments;
  expression.arguments.erase(expression.arguments.begin());
  expression.resolved_target = true;
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
