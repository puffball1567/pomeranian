// @koichiro
// @spatial
// @initcheck
#include "map_predicates.hpp"
#include "arrow_arguments.hpp"
#include "callable_proofs.hpp"
#include "function_types.hpp"
#include "generic_copy_values.hpp"
#include "generic_types.hpp"
#include "maps.hpp"
#include "records.hpp"
#include "type_parameter_defaults.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
FunctionShape predicate_context(const std::string& table, std::size_t parameters) {
  const auto [key, value] = map_shape(table);
  if (key.empty()) throw std::runtime_error("Map predicate requires Map<K,V>");
  if (parameters == 1) return {{value}, "bool"};
  if (parameters == 2) return {{value, key}, "bool"};
  throw std::runtime_error("Map predicate must have type (value[, key]) => boolean");
}

void specialize_map_predicate(Expression& value, const checking::Scope& scope, const checking::Signatures& signatures) {
  auto& predicate = value.arguments.at(1);
  if (predicate.kind != "name" || scope.count(predicate.text)) return;
  const auto found = signatures.find(predicate.text);
  if (found == signatures.end()) return;
  const auto& signature = found->second;
  if (signature.global_constant || signature.exported || signature.rest_parameter || signature.type_parameters.empty()) return;
  const auto prefix = resolve_generic_prefix(signature, predicate.type_arguments);
  if (prefix.size() == signature.type_parameters.size()) return;

  const auto captures = value.arguments.size() - 2;
  if (signature.parameters.size() < captures)
    throw std::runtime_error("Map predicate capture count mismatch");
  const auto shape = predicate_context(value.arguments.at(0).type, signature.parameters.size() - captures);
  std::map<std::string, std::string> inferred;
  for (std::size_t i = 0; i < prefix.size(); ++i)
    inferred.emplace(signature.type_parameters.at(i), prefix.at(i));
  const auto infer = [&](std::size_t index, const std::string& actual) {
    if (!infer_type_parameters(signature.parameters.at(index).type, actual, inferred))
      throw std::runtime_error("Map predicate has conflicting type arguments: " + predicate.text);
  };
  for (std::size_t i = 0; i < captures; ++i) {
    const auto& actual = value.arguments.at(i + 2);
    const auto binding = scope.find(actual.text);
    infer(i, actual.kind == "name" && binding != scope.end() ? binding->second.type : actual.type);
  }
  for (std::size_t i = 0; i < shape.parameters.size(); ++i) infer(captures + i, shape.parameters.at(i));
  predicate.type_arguments = resolve_generic_arguments(signature, prefix, inferred);
}
}

bool map_predicate_operation(const std::string& kind) {
  return kind == "map-filter" || kind == "map-partition";
}

void require_map_predicate_operands(const Expression& value) {
  if (value.arguments.size() != 2 || !value.type_arguments.empty())
    throw std::runtime_error("Map predicate requires a Map and one callback without type arguments");
}

void prepare_map_predicate_callback(Expression& value, const checking::Scope& scope,
                                    checking::Signatures& signatures) {
  const auto& predicate = value.arguments.at(1);
  if (checking::has_contextual_arrow_parameters(predicate, signatures)) {
    const auto& signature = signatures.at(predicate.text);
    const auto shape = predicate_context(value.arguments.at(0).type, signature.parameters.size() - signature.captures.size());
    checking::supply_arrow_context(predicate, shape, signatures);
  }
  Expression call{"indirect-call", "", {value.arguments.at(1)}};
  checking::lower_immediate_captures(call, scope, signatures);
  value.arguments.at(1) = std::move(call.arguments.at(0));
  value.arguments.insert(value.arguments.end(), call.arguments.begin() + 1, call.arguments.end());
  specialize_map_predicate(value, scope, signatures);
}

void check_map_predicate(Expression& value) {
  const auto& table = value.arguments.at(0).type;
  const auto [key, element] = map_shape(table);
  if (key.empty()) throw std::runtime_error("Map predicate requires Map<K,V>");
  auto& predicate = value.arguments.at(1);
  guard_known_callback(predicate);
  if (!structurally_nonnull_callable(predicate))
    throw std::runtime_error("Map predicate requires a proven non-null callback");
  if (!is_function_type(predicate.type))
    throw std::runtime_error("Map predicate must have type (value[, key]) => boolean");
  const auto shape = function_shape(predicate.type);
  const auto captures = value.arguments.size() - 2;
  if (shape.result != "bool" || shape.parameters.size() < captures + 1 ||
      shape.parameters.size() > captures + 2 ||
      shape.parameters.at(captures) != element ||
      (shape.parameters.size() == captures + 2 && shape.parameters.back() != key))
    throw std::runtime_error("Map predicate must have type (value[, key]) => boolean");
  for (std::size_t i = 0; i < captures; ++i) {
    const auto& type = value.arguments.at(i + 2).type;
    if (shape.parameters.at(i) != type || !generic_copy_value_type(type))
      throw std::runtime_error("Map predicate captures must be copyable values");
  }
  value.type = value.kind == "map-filter" ? table :
      record_type({{"accepted", table}, {"rejected", table}});
  value.text.clear();
}
}
