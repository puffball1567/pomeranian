#include "saved_rest_functions.hpp"
#include "class_static_getters.hpp"
#include "generic_function_values.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
void lower_saved_rest_function(Statement& declaration, Scope& scope,
                               const Signatures& signatures) {
  if (declaration.kind != "const") return;
  auto reference = declaration.value;
  if (reference.kind == "name") {
    // Lexical values, including uninitialized declarations, retain their
    // ordinary alias/TDZ rules instead of resolving to a global function.
    if (scope.count(reference.text)) return;
  } else if (reference.kind == "class-static-reference") {
    lower_class_static_access(reference, scope, signatures);
  } else return;
  if (reference.kind != "name") return;
  const auto found = signatures.find(reference.text);
  if (found == signatures.end() || !found->second.rest_parameter ||
      found->second.value_method || found->second.exported ||
      found->second.global_constant || found->second.class_static_getter) return;
  if (!declaration.type.empty())
    throw std::runtime_error("rest function values require an inferred const binding");
  // Reuse complete generic, constraint and function-value ownership checking.
  // Later invocations restore this specialization before ordinary packing.
  specialize_function_reference(reference, found->second, "");
  auto& binding = scope.at(declaration.name);
  binding.capture_target = reference.text;
  binding.direct_bound_target = true;
  binding.callable_type_arguments = reference.type_arguments;
  declaration.operation = "$bound-callable";
  declaration.type = reference.type;
  declaration.value = std::move(reference);
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
