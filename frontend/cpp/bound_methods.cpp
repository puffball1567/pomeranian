// @koichiro
#include "bound_methods.hpp"
#include "class_getters.hpp"
#include "collection_access.hpp"
#include "function_types.hpp"
#include "generic_bound_methods.hpp"
#include "owning_bound_methods.hpp"
#include "method_overloads.hpp"
#include "native_unions.hpp"
#include "native_structs.hpp"
#include "records.hpp"
#include "value_methods.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
namespace {
void check_visible_annotation(const Statement& declaration, const Signature& signature,
                              std::size_t environment_size) {
  if (environment_size > signature.parameters.size())
    throw std::runtime_error("invalid bound callable environment");
  std::vector<std::string> parameters;
  for (std::size_t i = environment_size; i < signature.parameters.size(); ++i)
    parameters.push_back(signature.parameters.at(i).type);
  if (!declaration.type.empty() && declaration.type != function_type(parameters, signature.result))
    throw std::runtime_error("bound callable annotation mismatch");
}
std::string complete_signature(const Signature& signature) {
  std::vector<std::string> parameters;
  for (const auto& parameter : signature.parameters) parameters.push_back(parameter.type);
  return function_type(parameters, signature.result);
}
}

void lower_bound_value_method(Statement& declaration, Scope& scope,
    const Signatures& signatures, std::size_t& ordinal,
    const std::function<void(Expression&)>& check_receiver) {
  if (declaration.kind != "const" || declaration.value.kind != "record-field") return;
  auto& access = declaration.value;
  if (access.arguments.size() != 1) throw std::runtime_error("invalid bound method receiver");
  auto& receiver = access.arguments.front();
  check_receiver(receiver);
  if (lower_class_getter_read(access, signatures)) return;
  if (native_union_type(receiver.type) || native_struct_type(receiver.type) || lower_collection_property(access)) {
    Expression checked{"checked-value", "", {}, receiver.type};
    checked.arguments.push_back(std::move(receiver));
    receiver = std::move(checked);
    return;
  }
  if (record_type_name(receiver.type)) {
    for (const auto& field : record_fields(receiver.type)) {
      if (field.first != access.text) continue;
      if (!access.type_arguments.empty()) throw std::runtime_error("function-valued fields do not accept type arguments");
      // Preserve ordinary field access, without checking its receiver twice.
      Expression checked{"checked-value", "", {}, receiver.type};
      checked.arguments.push_back(std::move(receiver));
      receiver = std::move(checked);
      return;
    }
  }
  const auto target = select_bound_value_method(access.text, receiver.type, declaration.type, scope, signatures, access.method_lookup);
  // Rest syntax belongs to the retained source declaration, not to a plain
  // function-pointer type whose last parameter happens to be an Array.
  if (signatures.at(target).rest_parameter && !declaration.type.empty())
    throw std::runtime_error("saved rest methods require an inferred const binding");
  auto types = access.type_arguments;
  const auto signature = specialize_bound_method_signature(signatures.at(target), types, declaration.type, receiver.type);
  check_visible_annotation(declaration, signature, 1);
  Statement snapshot;
  // A move-only receiver becomes one private mutable owner. The immutable
  // callable and its aliases retain that same storage for checked borrowing.
  snapshot.kind = owning_bound_method(signature) ? "let" : "const";
  snapshot.name = "local_" + std::to_string(ordinal++);
  snapshot.type = receiver.type;
  snapshot.value = std::move(receiver);
  auto& binding = scope.at(declaration.name);
  binding.capture_target = target;
  binding.direct_bound_target = true;
  binding.owning_bound_receiver = owning_bound_method(signature);
  if (binding.owning_bound_receiver) binding.borrowed_capture_indices.insert(0);
  binding.callable_type_arguments = types;
  binding.capture_arguments = {Expression{"bound-capture", snapshot.name, {}, snapshot.type}};
  declaration.body.push_back(std::move(snapshot));
  declaration.operation = "$bound-callable";
  // This identity never becomes a function-pointer ABI: declarations are
  // removed and local calls restore the checked receiver/signature directly.
  declaration.type = binding.owning_bound_receiver
      ? "$owning-bound:" + target : complete_signature(signature);
  declaration.value = Expression{"function-ref", target, {}, declaration.type};
  declaration.value.type_arguments = std::move(types);
}

void lower_bound_callable_alias(Statement& declaration, Scope& scope,
    const Signatures& signatures) {
  if (declaration.kind != "const" || declaration.value.kind != "name") return;
  const auto found = scope.find(declaration.value.text);
  if (found == scope.end() || found->second.capture_target.empty()) return;
  const auto original = found->second;
  if (!declaration.value.type_arguments.empty()) throw std::runtime_error("local function values do not accept type arguments");
  if (!original.initialized) throw std::runtime_error("bound callable alias used before initialization");
  if (signatures.at(original.capture_target).rest_parameter && !declaration.type.empty())
    throw std::runtime_error("saved rest methods require an inferred const binding");
  const auto concrete = specialize_callable_signature(signatures.at(original.capture_target), original.callable_type_arguments);
  check_visible_annotation(declaration, concrete, original.capture_arguments.size());
  auto& binding = scope.at(declaration.name);
  binding.capture_target = original.capture_target;
  binding.capture_arguments = original.capture_arguments;
  binding.callable_type_arguments = original.callable_type_arguments;
  binding.direct_bound_target = original.direct_bound_target;
  binding.owning_bound_receiver = original.owning_bound_receiver;
  binding.borrowed_capture_indices = original.borrowed_capture_indices;
  declaration.type = original.type;
  if (original.direct_bound_target) {
    declaration.operation = "$bound-callable";
    declaration.value = Expression{"function-ref", original.capture_target, {}, original.type};
    declaration.value.type_arguments = original.callable_type_arguments;
  } else declaration.value = Expression{"bound-capture", original.symbol, {}, original.type};
}

void expand_bound_callable_snapshots(std::vector<Statement>& body) {
  bool any = false;
  for (const auto& statement : body)
    any = any || (statement.kind == "const" && statement.operation == "$bound-callable");
  if (!any) return;
  std::vector<Statement> expanded;
  for (auto& statement : body) {
    if (statement.kind == "const" && statement.operation == "$bound-callable") {
      for (auto& snapshot : statement.body) expanded.push_back(std::move(snapshot));
      continue;
    }
    expanded.push_back(std::move(statement));
  }
  body = std::move(expanded);
}
}

// @spatial
// @initcheck
