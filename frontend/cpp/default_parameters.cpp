// @koichiro
#include "syntax.hpp"
#include "default_invariants.hpp"
#include "generic_defaults.hpp"
#include <stdexcept>

namespace source_frontend {
bool has_default_parameters(const std::vector<Parameter>& parameters) {
  for (const auto& parameter : parameters)
    if (!parameter.default_value.kind.empty()) return true;
  return false;
}
std::string default_adapter_name(const std::string& name, std::size_t arity) {
  return "$default_" + name + "_" + std::to_string(arity);
}
// Non-rest calls are redirected after type checking. Rest calls with omitted
// fixed suffixes select these adapters after lexical target resolution.
void lower_default_parameters(std::vector<Function>& functions) {
  std::vector<Function> adapters;
  for (auto& fn : functions) {
    const auto fixed = fn.parameters.size() - (fn.rest_parameter ? 1u : 0u);
    std::size_t first = fixed;
    for (std::size_t i = 0; i < fixed; ++i) {
      if (!fn.parameters.at(i).default_value.kind.empty()) {
        if (first == fixed) first = i;
      } else if (first != fixed) {
        throw std::runtime_error("required parameter cannot follow a default parameter: " + fn.name);
      }
    }
    if (first == fixed) continue;
    // Bound adapter expansion independently of expression and block limits.
    if (fn.parameters.size() > 64) throw std::runtime_error("default-parameter function exceeds 64 parameters");
    for (std::size_t arity = first; arity < fixed; ++arity) {
      Function adapter;
      adapter.source_module = fn.source_module;
      adapter.source_imports = fn.source_imports;
      adapter.name = default_adapter_name(fn.name, arity);
      adapter.default_target = fn.name;
      adapter.result_type = fn.result_type;
      adapter.must_use_result = fn.must_use_result;
      adapter.no_source_throw = fn.no_source_throw;
      Expression call{"call", fn.name, {}};
      call.resolved_target = true;
      configure_generic_default_adapter(fn, adapter, call);
      // The adapter supplies the final Array directly, not as a rest element.
      call.rest_packed = fn.rest_parameter;
      for (std::size_t i = 0; i < fn.parameters.size(); ++i) {
        const auto& parameter = fn.parameters.at(i);
        if (i < arity) {
          adapter.parameters.push_back(Parameter{parameter.name, parameter.type});
          const auto effect = fn.reference_effects.find(parameter.name);
          if (effect != fn.reference_effects.end()) adapter.reference_effects.insert(*effect);
        } else {
          Statement local;
          local.kind = "let"; local.name = parameter.name; local.type = parameter.type;
          local.value = fn.rest_parameter && i == fixed ? Expression{"array-new", "", {}} : parameter.default_value;
          adapter.body.push_back(local);
        }
        call.arguments.push_back(Expression{"name", parameter.name, {}});
      }
      project_invariant_defaults(fn, adapter);
      Statement invoke;
      invoke.kind = fn.result_type == "void" ? "discard" : "return";
      invoke.value = call;
      adapter.body.push_back(invoke);
      adapters.push_back(adapter);
    }
  }
  functions.insert(functions.end(), adapters.begin(), adapters.end());
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
