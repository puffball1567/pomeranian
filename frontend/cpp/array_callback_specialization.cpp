// @koichiro
#include "array_callback_specialization.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "owned_array_callbacks.hpp"
#include "owned_arrays.hpp"
#include "generic_types.hpp"
#include "type_parameter_defaults.hpp"
#include "array_callback_overloads.hpp"
#include "class_static_getters.hpp"
#include <stdexcept>

namespace source_frontend {
void infer_array_callback_specialization(Expression& value,
    const checking::Scope& scope, checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check) {
  const auto arity = array_algorithm_arity(value.kind);
  auto& callback = value.arguments.at(1);
  lower_class_static_access(callback, scope, signatures);
  if (callback.kind != "name" || scope.count(callback.text)) return;
  select_array_callback_overload(value, signatures, check);
  const auto found = signatures.find(callback.text);
  if (found == signatures.end()) return;
  const auto& signature = found->second;
  if (signature.global_constant || signature.exported || signature.rest_parameter || signature.type_parameters.empty()) return;
  const auto prefix = resolve_generic_prefix(signature, callback.type_arguments);
  if (prefix.size() == signature.type_parameters.size()) {
    callback.type_arguments = prefix;
    return;
  }
  auto element = owned_array_callback_operation(value.kind) ? owned_array_payload(value.arguments.at(0).type) : dynamic_array_element(value.arguments.at(0).type);
  if (element.empty()) element = array_element(value.arguments.at(0).type);
  if (element.empty()) return;
  const auto captures = value.arguments.size() - arity;
  const bool reduce = value.kind == "array-reduce" || value.kind == "array-reduceRight" || value.kind == "dynamic-box-reduce" || value.kind == "dynamic-box-reduce-right";
  const bool compare = value.kind == "array-toSorted" || value.kind == "dynamic-box-sort";
  const std::size_t operands = reduce || compare ? 2 : 1;
  if (signature.parameters.size() != captures + operands &&
      (compare || signature.parameters.size() != captures + operands + 1)) return;
  std::map<std::string, std::string> inferred;
  for (std::size_t i = 0; i < prefix.size(); ++i)
    inferred.emplace(signature.type_parameters.at(i), prefix.at(i));
  const auto infer = [&](std::size_t i, const std::string& actual) {
    if (!actual.empty() && !infer_type_parameters(signature.parameters.at(i).type, actual, inferred))
      throw std::runtime_error("array callback has conflicting type arguments: " + callback.text);
  };
  for (std::size_t i = 0; i < captures; ++i) {
    const auto& actual = value.arguments.at(arity + i);
    const auto binding = scope.find(actual.text);
    infer(i, actual.kind == "name" && binding != scope.end() ? binding->second.type : actual.type);
  }
  infer(captures + (reduce ? 1 : 0), element);
  if (compare) infer(captures + 1, element);
  else if (signature.parameters.size() == captures + operands + 1) infer(captures + operands, "i64");
  if (reduce) {
    std::vector<std::string> selected;
    for (const auto& name : signature.type_parameters) {
      const auto evidence = inferred.find(name);
      selected.push_back(evidence == inferred.end() ? std::string{} : evidence->second);
    }
    const auto& accumulator = signature.parameters.at(captures).type;
    const auto context = generic_type_arguments_available(accumulator, signature, selected)
        ? specialize_type(accumulator, signature, selected) : std::string{};
    auto& seed = value.arguments.at(2);
    check(seed, context);
    infer(captures, seed.type);
    // Type-checking the seed early must not change its runtime position or
    // resolve an already lowered lexical name a second time.
    seed = Expression{"checked-value", "", {std::move(seed)}};
  }
  callback.type_arguments = resolve_generic_arguments(signature, prefix, inferred);
}
}
// @spatial
// @initcheck
// @koichiro file-wide ownership checking; no declaration follows this marker.
