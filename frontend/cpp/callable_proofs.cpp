// @koichiro
#include "callable_proofs.hpp"
#include "function_types.hpp"

namespace source_frontend {
bool structurally_nonnull_callable(const Expression& value) {
  if (value.kind == "function-ref") return true;
  if (value.kind == "select" && value.arguments.size() == 3)
    return structurally_nonnull_callable(value.arguments.at(1)) &&
        structurally_nonnull_callable(value.arguments.at(2));
  if (value.kind == "function-coalesce" && value.arguments.size() == 2)
    return structurally_nonnull_callable(value.arguments.at(0)) ||
        structurally_nonnull_callable(value.arguments.at(1));
  return false;
}

bool same_callable_fallback(const Expression& left, const Expression& right) {
  return left.kind == "function-ref" && right.kind == "function-ref" &&
      left.text == right.text && left.type == right.type &&
      left.type_arguments == right.type_arguments;
}

Expression known_callable_fallback(const Expression& value) {
  if (!is_function_type(value.type)) return Expression{};
  if (value.kind == "function-ref") {
    auto leaf = value;
    leaf.callable_fallback.clear();
    return leaf;
  }
  if (value.kind == "select" && value.arguments.size() == 3) {
    const auto left = known_callable_fallback(value.arguments.at(1));
    const auto right = known_callable_fallback(value.arguments.at(2));
    if (!left.kind.empty() && !right.kind.empty()) return left;
  }
  if (value.kind == "function-coalesce" && value.arguments.size() == 2) {
    const auto left = known_callable_fallback(value.arguments.at(0));
    if (!left.kind.empty()) return left;
    return known_callable_fallback(value.arguments.at(1));
  }
  if (value.callable_fallback.size() == 1) {
    const auto& leaf = value.callable_fallback.front();
    if (leaf.kind == "function-ref" && leaf.type == value.type &&
        leaf.arguments.empty() && leaf.callable_fallback.empty()) return leaf;
  }
  return Expression{};
}

void guard_known_callback(Expression& value) {
  if (structurally_nonnull_callable(value)) return;
  const auto fallback = known_callable_fallback(value);
  if (fallback.kind.empty()) return;
  // Preserve the actual saved pointer, its identity and initializer effects.
  // Existing KIR coalescing independently proves non-nullness; this pure leaf
  // is never invoked when the immutable saved value is used.
  value = Expression{"function-coalesce", "", {value, fallback}, value.type};
}

namespace checking {
void retain_nonnull_callable(const Statement& declaration, Scope& scope) {
  if (declaration.kind != "const") return;
  auto& binding = scope.at(declaration.name);
  if (!binding.capture_target.empty()) return;
  const auto leaf = known_callable_fallback(declaration.value);
  if (!leaf.kind.empty()) binding.callable_fallback = {leaf};
}
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
