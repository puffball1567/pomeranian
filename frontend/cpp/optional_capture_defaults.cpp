#include "optional_capture_defaults.hpp"
#include <stdexcept>

namespace source_frontend::checking {
bool lower_optional_capture_defaults(Expression& expression, const Scope& scope,
                                      Signatures& signatures) {
  if (expression.kind != "optional-call" || expression.resolved_target || expression.arguments.empty()) return false;
  const auto& callee = expression.arguments.front();
  std::string target;
  std::size_t saved = 0;
  const bool immediate = callee.kind == "local-function-ref";
  if (immediate) target = callee.text;
  else if (callee.kind == "name") {
    if (!callee.type_arguments.empty()) return false;
    const auto found = scope.find(callee.text);
    if (found == scope.end()) return false;
    const auto& binding = found->second;
    if (!binding.constant || !binding.initialized || !binding.direct_bound_target ||
        binding.capture_target.empty()) return false;
    target = binding.capture_target;
    saved = binding.capture_arguments.size();
  } else return false;
  const auto found = signatures.find(target);
  if (found == signatures.end() || !found->second.type_parameters.empty() ||
      found->second.rest_parameter || !has_default_parameters(found->second.parameters)) return false;
  const auto& before = found->second;
  if (immediate) saved = before.captures.size();
  if (saved > before.parameters.size()) throw std::runtime_error("invalid optional callable environment");
  const auto supplied = expression.arguments.size() - 1;
  if (supplied >= before.parameters.size() - saved) return false;
  lower_immediate_captures(expression, scope, signatures);
  const auto& signature = signatures.at(target);
  const auto total = expression.arguments.size() - 1;
  auto required = signature.parameters.size();
  while (required > 0 && !signature.parameters.at(required - 1).default_value.kind.empty()) --required;
  if (total < required || total > signature.parameters.size() || total < signature.captures.size())
    throw std::runtime_error("optional captured call argument count mismatch");
  // A bound receiver is an original required parameter; lexical captures were
  // prepended after adapters were named. Only the latter leave the arity key.
  const auto adapter = default_adapter_name(target, total - signature.captures.size());
  if (!signatures.count(adapter)) throw std::runtime_error("missing optional captured default adapter");
  expression.arguments.front() = Expression{"name", adapter, {}};
  expression.resolved_target = true;
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
