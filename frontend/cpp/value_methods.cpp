// @koichiro
#include "value_methods.hpp"
#include "class_getters.hpp"
#include "collection_methods.hpp"
#include "method_overloads.hpp"
#include "records.hpp"
#include <algorithm>
#include <map>
#include <set>
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
Expression checked_receiver(Expression receiver) {
  Expression checked;
  checked.kind = "checked-value";
  checked.type = receiver.type;
  checked.arguments.push_back(std::move(receiver));
  return checked;
}
}
void prepare_value_methods(std::vector<Function>& functions) {
  std::map<std::string, std::size_t> declarations;
  std::map<std::string, std::set<std::pair<bool, std::vector<std::string>>>> overloads;
  for (const auto& fn : functions) {
    ++declarations[fn.name];
    if (!fn.value_method) continue;
    if (fn.parameters.empty() || fn.parameters.front().name != "this" || fn.c_export)
      throw std::runtime_error("invalid value method declaration: " + fn.name);
    std::vector<std::string> parameters;
    for (const auto& parameter : fn.parameters) parameters.push_back(parameter.type);
    if (!overloads[fn.name].emplace(fn.rest_parameter, std::move(parameters)).second)
      throw std::runtime_error("duplicate value method receiver and parameter types: " + fn.name);
  }
  for (const auto& [name, types] : overloads)
    if (types.size() != declarations.at(name))
      throw std::runtime_error("value method conflicts with function or module constant: " + name);
  for (std::size_t i = 0; i < functions.size(); ++i) {
    auto& fn = functions.at(i);
    if (!fn.value_method) continue;
    if (fn.value_method_name.empty()) fn.value_method_name = fn.name;
    if (overloads.at(fn.name).size() == 1) continue;
    if (fn.public_export)
      throw std::runtime_error("overloaded value method requires a separately named export wrapper: " + fn.name);
    fn.name = "$method_" + std::to_string(i);
  }
}

void reject_overloaded_value_method_use(const std::string& name,
                                        const checking::Signatures& signatures) {
  for (const auto& [target, signature] : signatures)
    if (signature.value_method && signature.value_method_name == name && target != name)
      throw std::runtime_error("overloaded value method requires member-call syntax: " + name);
}

void bind_value_method_shadows(Expression& reference, const checking::Scope& scope,
                               checking::Signatures& signatures) {
  if (reference.kind != "local-function-ref") return;
  auto& signature = signatures.at(reference.text);
  for (const auto& dependency : reference.arguments) {
    if (dependency.kind != "method-shadow" || !scope.count(dependency.text)) continue;
    signature.value_method_shadows.insert(dependency.text);
    const auto explicit_count = signature.parameters.size() - signature.captures.size();
    for (std::size_t arity = 0; arity < explicit_count; ++arity) {
      const auto adapter = signatures.find(default_adapter_name(reference.text, arity));
      if (adapter != signatures.end()) adapter->second.value_method_shadows.insert(dependency.text);
    }
  }
  reference.arguments.erase(std::remove_if(reference.arguments.begin(), reference.arguments.end(),
      [](const Expression& dependency) { return dependency.kind == "method-shadow"; }), reference.arguments.end());
}

void lower_value_method_call(Expression& call, const checking::Scope& scope,
                             const checking::Signatures& signatures,
                             const std::function<void(Expression&, const std::string&)>& check_argument) {
  if (call.kind != "member-call" || call.arguments.empty())
    throw std::runtime_error("invalid value method call");
  const auto& receiver = call.arguments.front();
  Expression property{"record-field", call.text, {call.arguments.front()}};
  property.type_arguments = call.type_arguments;
  if (lower_class_getter_read(property, signatures)) {
    call.arguments.front() = std::move(property); call.kind = "indirect-call"; call.text.clear(); return;
  }
  if (record_type_name(receiver.type)) {
    for (const auto& field : record_fields(receiver.type)) {
      if (field.first != call.text) continue;
      if (!call.type_arguments.empty()) throw std::runtime_error("function-valued fields do not accept type arguments");
      call.arguments.front() = Expression{"record-field", call.text, {checked_receiver(std::move(call.arguments.front()))}};
      call.kind = "indirect-call";
      call.text.clear();
      return;
    }
  }
  call.arguments.front() = checked_receiver(std::move(call.arguments.front()));
  if (lower_collection_method_call(call, signatures)) return;
  const auto target = select_value_method_call(call, scope, signatures, check_argument);
  call.kind = "call";
  call.text = target;
}

}

// @spatial
// @initcheck
