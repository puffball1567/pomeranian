// @koichiro
#include "array_callback_overloads.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "owned_array_callbacks.hpp"
#include "owned_arrays.hpp"
#include "function_overloads.hpp"
#include <stdexcept>

namespace source_frontend {
void select_array_callback_overload(Expression& value,
    const checking::Signatures& signatures, const CheckOverloadArgument& check) {
  const auto arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() != arity) return;
  auto& callback = value.arguments.at(1);
  const auto candidates = function_overload_candidates(callback.text, signatures);
  if (candidates.empty()) return;
  select_array_callback_candidates(value, candidates, 0, signatures, check);
}
void select_array_callback_candidates(Expression& value,
    const std::vector<std::string>& candidates, std::size_t captures,
    const checking::Signatures& signatures, const CheckOverloadArgument& check) {
  const auto arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() < arity || value.arguments.size() - arity != captures)
    throw std::runtime_error("invalid array callback environment");
  auto& callback = value.arguments.at(1);
  if (!callback.type_arguments.empty())
    throw std::runtime_error("overloaded array callbacks do not accept type arguments: " + callback.text);
  auto element = owned_array_callback_operation(value.kind) ? owned_array_payload(value.arguments.at(0).type) : dynamic_array_element(value.arguments.at(0).type);
  if (element.empty()) element = array_element(value.arguments.at(0).type);
  if (element.empty()) return;
  const bool reduce = value.kind == "array-reduce" || value.kind == "array-reduceRight" || value.kind == "dynamic-box-reduce" || value.kind == "dynamic-box-reduce-right";
  const bool compare = value.kind == "array-toSorted" || value.kind == "dynamic-box-sort";
  const std::size_t operands = reduce || compare ? 2 : 1;
  std::vector<std::string> viable;
  for (const auto& target : candidates) {
    const auto& signature = signatures.at(target);
    const auto& parameters = signature.parameters;
    if (signature.rest_parameter || signature.exported || !signature.type_parameters.empty()) continue;
    if (parameters.size() != captures + operands && (compare || parameters.size() != captures + operands + 1)) continue;
    if (parameters.at(captures + (reduce ? 1 : 0)).type != element) continue;
    if (compare && parameters.at(captures + 1).type != element) continue;
    if (!compare && parameters.size() == captures + operands + 1 && parameters.at(captures + operands).type != "i64") continue;
    viable.push_back(target);
  }
  if (viable.empty()) throw std::runtime_error("no matching array callback overload: " + callback.text);
  if (reduce) {
    auto context = signatures.at(viable.front()).parameters.at(captures).type;
    for (const auto& target : viable)
      if (signatures.at(target).parameters.at(captures).type != context) { context.clear(); break; }
    auto& seed = value.arguments.at(2);
    check(seed, context);
    std::vector<std::string> remaining;
    for (const auto& target : viable)
      if (signatures.at(target).parameters.at(captures).type == seed.type) remaining.push_back(target);
    viable = std::move(remaining);
    Expression checked{"checked-value", "", {}, seed.type};
    checked.arguments.push_back(std::move(seed));
    seed = std::move(checked);
  }
  if (viable.empty()) throw std::runtime_error("no matching array callback seed type: " + callback.text);
  if (viable.size() != 1) throw std::runtime_error("ambiguous array callback overload: " + callback.text);
  callback.text = viable.front();
}
}

// @spatial
// @initcheck
