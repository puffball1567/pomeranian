// @koichiro
#include "array_method_overload_inference.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "owned_array_callbacks.hpp"
#include "owned_arrays.hpp"
#include "generic_types.hpp"
#include "type_parameter_defaults.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
struct Candidate {
  std::string target;
  std::vector<std::string> prefix;
  std::map<std::string, std::string> inferred;
  std::string accumulator_context;
};
// Deduction accepts symbolic patterns. Selection additionally requires exact
// specialized parameter types, so a concrete/container mismatch is not viable.
bool match_parameter(const checking::Signature& signature, std::size_t index,
    const std::string& actual, Candidate& candidate) {
  const auto& formal = signature.parameters.at(index).type;
  if (!infer_type_parameters(formal, actual, candidate.inferred)) return false;
  const auto types = resolve_generic_arguments(signature, candidate.prefix, candidate.inferred, true);
  return generic_type_arguments_available(formal, signature, types) &&
      specialize_type(formal, signature, types) == actual;
}
bool initial_candidate(const Expression& value, const std::string& target,
    const checking::Signature& signature, const std::string& element,
    std::size_t arity, bool reduce, bool compare, Candidate& candidate) {
  const std::size_t operands = reduce || compare ? 2 : 1;
  if (signature.rest_parameter || signature.exported || signature.global_constant ||
      (signature.parameters.size() != 1 + operands &&
       (compare || signature.parameters.size() != 2 + operands))) return false;
  candidate.target = target;
  candidate.prefix = resolve_generic_prefix(signature, value.arguments.at(1).type_arguments);
  for (std::size_t i = 0; i < candidate.prefix.size(); ++i)
    candidate.inferred.emplace(signature.type_parameters.at(i), candidate.prefix.at(i));
  if (!match_parameter(signature, 0, value.arguments.at(arity).type, candidate) ||
      !match_parameter(signature, reduce ? 2 : 1, element, candidate)) return false;
  if (compare && !match_parameter(signature, 2, element, candidate)) return false;
  if (!compare && signature.parameters.size() == 2 + operands &&
      !match_parameter(signature, 1 + operands, "i64", candidate)) return false;
  if (reduce) {
    // As in single-target inference, only operand/explicit evidence supplies
    // seed context. An otherwise unused fallback default must not type a seed.
    std::vector<std::string> evidence;
    for (const auto& name : signature.type_parameters) {
      const auto found = candidate.inferred.find(name);
      evidence.push_back(found == candidate.inferred.end() ? std::string{} : found->second);
    }
    const auto& accumulator = signature.parameters.at(1).type;
    if (generic_type_arguments_available(accumulator, signature, evidence))
      candidate.accumulator_context = specialize_type(accumulator, signature, evidence);
  } else {
    // Missing result-only parameters cannot survive selection.
    resolve_generic_arguments(signature, candidate.prefix, candidate.inferred);
  }
  return true;
}
}

void select_inferred_array_method_overload(Expression& value,
    const std::vector<std::string>& candidates,
    const checking::Signatures& signatures, const CheckOverloadArgument& check) {
  const auto arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() != arity + 1)
    throw std::runtime_error("invalid inferred method callback environment");
  auto element = owned_array_callback_operation(value.kind)
      ? owned_array_payload(value.arguments.at(0).type) : dynamic_array_element(value.arguments.at(0).type);
  if (element.empty()) element = array_element(value.arguments.at(0).type);
  const bool reduce = value.kind == "array-reduce" || value.kind == "array-reduceRight" ||
      value.kind == "dynamic-box-reduce" || value.kind == "dynamic-box-reduce-right";
  const bool compare = value.kind == "array-toSorted" || value.kind == "dynamic-box-sort";
  std::vector<Candidate> viable;
  for (const auto& target : candidates) {
    Candidate candidate;
    try {
      if (!element.empty() && initial_candidate(value, target, signatures.at(target),
          element, arity, reduce, compare, candidate)) viable.push_back(std::move(candidate));
    } catch (const std::runtime_error&) {
      // Defaults/constraints can reject this candidate without selecting it or
      // checking/mutating any caller expression speculatively.
    }
  }
  if (viable.empty()) throw std::runtime_error("no matching inferred array method overload");
  if (reduce) {
    auto context = viable.front().accumulator_context;
    for (const auto& candidate : viable)
      if (candidate.accumulator_context != context) { context.clear(); break; }
    auto& seed = value.arguments.at(2);
    check(seed, context);
    std::vector<Candidate> remaining;
    for (auto& candidate : viable) {
      const auto& signature = signatures.at(candidate.target);
      try {
        if (match_parameter(signature, 1, seed.type, candidate)) {
          resolve_generic_arguments(signature, candidate.prefix, candidate.inferred);
          remaining.push_back(std::move(candidate));
        }
      } catch (const std::runtime_error&) {
        // Incompatible seed evidence/defaults eliminate only this candidate.
      }
    }
    viable = std::move(remaining);
    Expression checked{"checked-value", "", {}, seed.type};
    checked.arguments.push_back(std::move(seed));
    seed = std::move(checked);
  }
  if (viable.empty()) throw std::runtime_error("no matching inferred array method seed type");
  if (viable.size() != 1) throw std::runtime_error("ambiguous inferred array method overload");
  auto& callback = value.arguments.at(1);
  const auto& selected = viable.front();
  callback.text = selected.target;
  callback.type_arguments = resolve_generic_arguments(signatures.at(selected.target),
      selected.prefix, selected.inferred);
}
}
// @spatial
// @initcheck
// @koichiro file-wide ownership checking; no declaration follows this marker.
