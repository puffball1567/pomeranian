// @koichiro
#include "array_callback_inference.hpp"
#include "array_callback_specialization.hpp"
#include "array_method_callbacks.hpp"
#include "borrowed_array_callbacks.hpp"
#include "owning_bound_methods.hpp"
#include "owned_array_callbacks.hpp"
#include "arrays.hpp"
#include <utility>

namespace source_frontend {
void infer_array_callback_arguments(Expression& value, const checking::Scope& scope,
    checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check) {
  if (!owned_array_callback_operation(value.kind) &&
      (value.kind.rfind("array-", 0) != 0 || !array_algorithm_name(value.kind.substr(6)))) return;
  const auto arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() < arity) return;
  lower_array_method_callback(value, scope, signatures, check);
  if (!value.borrowed_array_target.empty()) return;
  // Receiver, element/index and accumulator evidence must be available before
  // converting a direct owning method into its private borrowed transport.
  infer_array_callback_specialization(value, scope, signatures, check);
  const auto& callback = value.arguments.at(1);
  const auto found = signatures.find(callback.text);
  if (callback.kind != "name" || found == signatures.end() ||
      !owning_bound_method(found->second) || value.arguments.size() != arity + 1) return;
  Expression call{"indirect-call", "", {callback, value.arguments.back()}};
  prepare_borrowed_array_callback(value, call, found->second);
  value.arguments.at(1) = std::move(call.arguments.at(0));
}
}
// @spatial
// @initcheck
// @koichiro file-wide ownership checking; no declaration follows this marker.
