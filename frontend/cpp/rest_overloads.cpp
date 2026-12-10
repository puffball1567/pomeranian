// @koichiro
#include "rest_overloads.hpp"
#include "dynamic_arrays.hpp"
#include "arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
bool viable_arity(const Expression& call, const checking::Signature& signature) {
  if (signature.rest_parameter && signature.parameters.empty()) throw std::runtime_error("rest overload requires a final Array parameter");
  const auto fixed = signature.parameters.size() - (signature.rest_parameter ? 1u : 0u);
  auto required = fixed;
  while (required > 0 && !signature.parameters.at(required - 1).default_value.kind.empty()) --required;
  if (call.arguments.size() < required || (!signature.rest_parameter && call.arguments.size() > fixed)) return false;
  if (signature.rest_parameter && call.arguments.size() >= fixed && call.arguments.size() - fixed > 64) return false;
  for (std::size_t i = 0; i < call.arguments.size(); ++i)
    if (call.arguments.at(i).kind == "argument-spread" && (!signature.rest_parameter || i < fixed)) return false;
  return true;
}
std::string argument_type(const checking::Signature& signature, std::size_t index, bool spread) {
  if (signature.rest_parameter && index + 1 >= signature.parameters.size())
    return spread ? signature.parameters.back().type : dynamic_array_element(signature.parameters.back().type);
  return signature.parameters.at(index).type;
}
}
std::string select_rest_overload(Expression& call, const std::vector<std::string>& candidates,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument) {
  std::vector<std::string> viable;
  for (const auto& target : candidates) if (viable_arity(call, signatures.at(target))) viable.push_back(target);
  if (viable.empty()) throw std::runtime_error("function overload argument count/spread mismatch: " + call.text);
  if (viable.size() == 1) return viable.front();
  // Type-check actuals once, preserving outer spread nodes for ordinary packing.
  for (std::size_t i = 0; i < call.arguments.size(); ++i) {
    auto& actual = call.arguments.at(i);
    const bool spread = actual.kind == "argument-spread";
    if (spread && actual.arguments.size() != 1) throw std::runtime_error("invalid overload spread argument");
    auto& operand = spread ? actual.arguments.front() : actual;
    auto context = argument_type(signatures.at(viable.front()), i, spread);
    for (const auto& target : viable)
      if (context != argument_type(signatures.at(target), i, spread)) { context.clear(); break; }
    check_argument(operand, context);
    if (operand.type == "void") throw std::runtime_error("void call cannot be used as an overload argument");
    std::vector<std::string> remaining;
    for (const auto& target : viable)
      if (operand.type == argument_type(signatures.at(target), i, spread) ||
          (spread && !array_element(operand.type).empty() &&
           array_element(operand.type) == dynamic_array_element(argument_type(signatures.at(target), i, true))))
        remaining.push_back(target);
    viable = std::move(remaining);
    if (viable.empty()) throw std::runtime_error("no matching function overload argument types: " + call.text);
    Expression checked{"checked-value", "", {}, operand.type};
    checked.arguments.push_back(std::move(operand));
    operand = std::move(checked);
  }
  if (viable.size() != 1) throw std::runtime_error("ambiguous function overload call: " + call.text);
  return viable.front();
}
}

// @spatial
// @initcheck
