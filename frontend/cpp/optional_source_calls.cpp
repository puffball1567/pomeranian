#include "optional_source_calls.hpp"
#include "function_overloads.hpp"
#include "generic_function_values.hpp"
#include "callable_defaults.hpp"
#include "owning_optional_calls.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
bool lower_optional_source_call(Expression& expression, const Scope& scope,
    Signatures& signatures, const CheckOverloadArgument& check_expression) {
  if (expression.kind != "optional-call" || expression.resolved_target || expression.arguments.empty()) return false;
  const auto callee = expression.arguments.front();
  Expression call;
  auto types = callee.type_arguments;
  if (callee.kind == "local-function-ref") {
    const auto target = signatures.find(callee.text);
    if (target == signatures.end() || !target->second.rest_parameter) return false;
    call = Expression{"indirect-call", "", expression.arguments};
    if (!lower_default_indirect_call(call, scope, signatures))
      throw std::runtime_error("local rest optional call could not resolve its declaration");
    // The immediate call already contains its capture prefix and operands.
    types = call.type_arguments;
  } else if (callee.kind == "record-field") {
    if (callee.arguments.size() != 1) throw std::runtime_error("invalid optional method receiver");
    call = Expression{"member-call", callee.text, callee.arguments};
  } else if (callee.kind == "name" || callee.kind == "class-static-reference") {
    if (callee.kind == "name" && scope.count(callee.text)) {
      const auto& binding = scope.at(callee.text);
      if (!binding.constant || !binding.initialized || !binding.direct_bound_target ||
          binding.capture_target.empty() ||
          (!signatures.at(binding.capture_target).rest_parameter && !binding.owning_bound_receiver)) return false;
      if (!types.empty()) throw std::runtime_error("local function values do not accept type arguments");
      call = Expression{"call", binding.capture_target, binding.capture_arguments};
      call.resolved_target = true;
      types = binding.callable_type_arguments;
    } else {
      auto candidates = function_overload_candidates(callee.text, signatures);
      const auto found = signatures.find(callee.text);
      if (candidates.empty()) {
        if (found == signatures.end() || found->second.global_constant ||
            found->second.class_static_getter || found->second.value_method) return false;
        candidates.push_back(callee.text);
      }
      bool rest = false;
      for (const auto& target : candidates) rest = rest || signatures.at(target).rest_parameter;
      if (!rest) return false;
      call = Expression{"call", callee.text, {}};
    }
  } else return false;
  call.type_arguments = std::move(types);
  call.method_lookup = callee.method_lookup;
  if (callee.kind != "local-function-ref")
    call.arguments.insert(call.arguments.end(), expression.arguments.begin() + 1, expression.arguments.end());
  // Ordinary checking selects overloads, specializes generics, packs rest
  // arrays and applies defaults. It also preserves getter/field precedence.
  check_expression(call, "");
  if (call.kind == "call" && owning_optional_target(call.text, signatures)) {
    // Declared owning methods and their bound identities are non-null. Keep
    // the checked direct call rather than inventing an ownership-bearing
    // function pointer. Optional-call syntax still has no usable result.
    expression.kind = "discarded-owner-call";
    expression.type = "void";
    expression.arguments = {std::move(call)};
    expression.resolved_target = true;
    return true;
  }
  if (call.kind == "call") {
    Expression reference{"name", call.text, {}};
    reference.type_arguments = call.type_arguments;
    // This private fixed-ABI reference consumes the already packed Array.
    // It does not make a rest function available as a source function value.
    specialize_function_reference(reference, signatures.at(call.text), "");
    call.arguments.insert(call.arguments.begin(), std::move(reference));
  } else if (call.kind != "indirect-call") {
    throw std::runtime_error("optional source call requires a callable target");
  }
  // Checked operands retain their runtime expression trees. The ordinary
  // optional-call lowering still suppresses arguments when a field/getter
  // produces null, without resolving renamed locals or receivers twice.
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
