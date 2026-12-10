// @koichiro
#include "checking.hpp"
#include "arrays.hpp"
#include "function_types.hpp"
#include "value_methods.hpp"
#include "capture_environments.hpp"
#include "arrow_results.hpp"
#include "arrow_arguments.hpp"
#include "generic_function_values.hpp"
#include "borrowed_captures.hpp"
#include "borrowed_array_callbacks.hpp"
#include "owning_bound_methods.hpp"
#include <stdexcept>

namespace source_frontend::checking {
void lower_immediate_captures(Expression& call, const Scope& scope, Signatures& signatures) {
  if (!call.arguments.empty() && call.arguments.at(0).kind == "name") {
    const auto found = scope.find(call.arguments.at(0).text);
    if (found != scope.end() && !found->second.capture_target.empty()) {
      const auto& binding = found->second;
      if (signatures.at(binding.capture_target).rest_parameter)
        throw std::runtime_error("saved rest methods require a direct local invocation");
      if (!call.arguments.at(0).type_arguments.empty())
        throw std::runtime_error("local function values do not accept type arguments");
      if (!binding.initialized) throw std::runtime_error("captured callable used before initialization");
      call.arguments.at(0) = Expression{binding.direct_bound_target ? "function-ref" : "bound-capture",
          binding.direct_bound_target ? binding.capture_target : binding.symbol, {}, binding.type};
      call.arguments.at(0).type_arguments = binding.callable_type_arguments;
      call.arguments.insert(call.arguments.begin() + 1, binding.capture_arguments.begin(), binding.capture_arguments.end());
      return;
    }
  }
  if (call.arguments.empty() || call.arguments.at(0).kind != "local-function-ref") return;
  auto& reference = call.arguments.at(0);
  bind_value_method_shadows(reference, scope, signatures);
  const auto environment = capture_environment(reference, scope, signatures.at(reference.text).constructor_snapshot);
  const auto& captures = environment.parameters;
  auto& signature = signatures.at(reference.text);
  if (!signature.capture_environment_configured) {
    const auto explicit_count = signature.parameters.size();
    signature.parameters.insert(signature.parameters.begin(), captures.begin(), captures.end());
    for (const auto& capture : captures) signature.captures.insert(capture.name);
    signature.captured_callables = environment.callables;
    signature.snapshot_only_captures = environment.snapshot_only;
    signature.callable_fallbacks = environment.callable_fallbacks;
    signature.capture_environment_configured = true;
    // Default adapters are created before lexical captures are known. Give
    // each adapter the same immutable environment prefix as its target.
    for (std::size_t arity = 0; arity < explicit_count; ++arity) {
      const auto found = signatures.find(default_adapter_name(reference.text, arity));
      if (found == signatures.end()) continue;
      found->second.parameters.insert(found->second.parameters.begin(), captures.begin(), captures.end());
      for (const auto& capture : captures) found->second.captures.insert(capture.name);
      found->second.captured_callables = environment.callables;
      found->second.snapshot_only_captures = environment.snapshot_only;
      found->second.callable_fallbacks = environment.callable_fallbacks;
      found->second.capture_environment_configured = true;
    }
  } else {
    // Lowered copies (for example default adapters) may reference the same
    // lifted function, but must agree on its concrete capture signature.
    check_capture_environment(signature, environment);
  }
  infer_local_arrow_result(reference.text, signatures);
  // Captures become private value parameters or NoConsume receiver borrows.
  // This immediate reference never escapes.
  reference.kind = "name"; reference.arguments.clear();
  call.arguments.insert(call.arguments.begin() + 1, environment.actuals.begin(), environment.actuals.end());
}

void lower_bound_capture(Statement& declaration, Scope& scope, Signatures& signatures) {
  if (declaration.kind != "const" || declaration.value.kind != "local-function-ref") return;
  bind_value_method_shadows(declaration.value, scope, signatures);
  bool captures = false;
  for (const auto& dependency : declaration.value.arguments)
    captures = captures || scope.count(dependency.text) != 0;
  const auto target = declaration.value.text;
  const auto& before = signatures.at(target);
  const bool rest = before.rest_parameter;
  if (!captures && !rest) return;
  if (rest && !declaration.type.empty())
    throw std::runtime_error("local rest arrows require an inferred const binding");
  supply_arrow_context(declaration.value, declaration.type, signatures);
  std::vector<std::string> explicit_types;
  for (std::size_t i = before.captures.size(); i < before.parameters.size(); ++i)
    explicit_types.push_back(before.parameters.at(i).type);
  Expression call{"indirect-call", "", {declaration.value}};
  lower_immediate_captures(call, scope, signatures);
  if (!declaration.type.empty() && declaration.type != function_type(explicit_types, before.result))
    throw std::runtime_error("captured callable annotation mismatch");
  auto& binding = scope.at(declaration.name);
  binding.capture_target = target;
  binding.callable_type_arguments = declaration.value.type_arguments;
  binding.direct_bound_target = true;
  // Freeze resolved symbols, not source spellings: a later nested scope may
  // shadow a captured name without changing the callable's lexical binding.
  for (std::size_t i = 1; i < call.arguments.size(); ++i) {
    const auto& argument = call.arguments.at(i);
    if (argument.kind == "bound-capture") binding.capture_arguments.push_back(argument);
    else {
      const auto& captured = scope.at(argument.text);
      Expression snapshot{"bound-capture", captured.symbol, {}, captured.type};
      snapshot.callable_fallback = captured.callable_fallback;
      binding.capture_arguments.push_back(std::move(snapshot));
    }
  }
  const auto& signature = signatures.at(target);
  std::vector<std::string> types;
  for (std::size_t i = 0; i < signature.parameters.size(); ++i) {
    const auto& parameter = signature.parameters.at(i);
    types.push_back(parameter.type);
    if (parameter.no_consume) binding.borrowed_capture_indices.insert(i);
  }
  if (borrowed_capture_signature(signature)) {
    declaration.type = "$borrowed-bound:" + target;
    declaration.value = Expression{"function-ref", target, {}, declaration.type};
  } else {
    declaration.type = function_type(types, signature.result);
    declaration.value = call.arguments.at(0);
    if (rest) specialize_function_reference(declaration.value, signature, "");
  }
  declaration.operation = "$bound-callable";
}

void lower_array_callback_captures(Expression& expression, const Scope& scope, Signatures& signatures) {
  const auto arity = array_algorithm_arity(expression.kind);
  if (expression.arguments.size() != arity) throw std::runtime_error("array algorithm argument count mismatch");
  Expression call{"indirect-call", "", {expression.arguments.at(1)}};
  lower_immediate_captures(call, scope, signatures);
  const auto target = signatures.find(call.arguments.at(0).text);
  if (target != signatures.end() && (borrowed_capture_signature(target->second) || owning_bound_method(target->second)))
    prepare_borrowed_array_callback(expression, call, target->second);
  expression.arguments.at(1) = call.arguments.at(0);
  // Environment values belong to this synchronous algorithm invocation.
  // They are never stored in an escaping callable object.
  expression.arguments.insert(expression.arguments.end(), call.arguments.begin() + 1, call.arguments.end());
}
}

// @spatial
// @initcheck
