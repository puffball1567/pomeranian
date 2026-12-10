// @koichiro
#include "function_overloads.hpp"
#include "function_types.hpp"
#include <map>
#include <set>
#include <stdexcept>
#include <utility>

namespace source_frontend {
void prepare_function_overloads(std::vector<Function>& functions, const std::string& entry) {
  std::map<std::string, std::vector<std::size_t>> groups;
  for (std::size_t i = 0; i < functions.size(); ++i) groups[functions.at(i).name].push_back(i);
  for (const auto& [name, indices] : groups) {
    if (indices.size() == 1) continue;
    if (name == entry) throw std::runtime_error("entry cannot be an overloaded function: " + name);
    std::set<std::pair<bool, std::vector<std::string>>> signatures;
    for (const auto index : indices) {
      const auto& function = functions.at(index);
      if (!function.named_function || function.global_constant || function.value_method || !function.foreign_cpp.empty())
        throw std::runtime_error("function overload conflicts with non-function declaration: " + name);
      if (!function.type_parameters.empty())
        throw std::runtime_error("generic function overloads are not supported: " + name);
      if (function.public_export)
        throw std::runtime_error("overloaded function requires a separately named export wrapper: " + name);
      std::vector<std::string> parameters;
      for (const auto& parameter : function.parameters) parameters.push_back(parameter.type);
      if (!signatures.emplace(function.rest_parameter, std::move(parameters)).second)
        throw std::runtime_error("duplicate function or module constant parameter types: " + name);
    }
    for (const auto index : indices) {
      auto& function = functions.at(index);
      function.function_overload_name = name;
      function.name = "$overload_" + std::to_string(index);
    }
  }
}

std::vector<std::string> function_overload_candidates(const std::string& name,
    const checking::Signatures& signatures) {
  std::vector<std::string> candidates;
  for (const auto& [target, signature] : signatures)
    if (!signature.function_overload_name.empty() && signature.function_overload_name == name)
      candidates.push_back(target);
  return candidates;
}

std::string select_overloaded_function_reference(const std::string& name,
    const std::string& expected, const checking::Signatures& signatures) {
  const auto candidates = function_overload_candidates(name, signatures);
  if (candidates.empty()) return {};
  if (!is_function_type(expected))
    throw std::runtime_error("overloaded function value requires a function type context: " + name);
  for (const auto& target : candidates) {
    const auto& signature = signatures.at(target);
    if (signature.rest_parameter) continue;
    std::vector<std::string> parameters;
    for (const auto& parameter : signature.parameters) parameters.push_back(parameter.type);
    if (function_type(parameters, signature.result) == expected) return target;
  }
  throw std::runtime_error("function type context selects no overload: " + name);
}
}

// @spatial
// @initcheck
