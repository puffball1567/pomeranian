// @koichiro
#include "overload_selection.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
std::string select_exact_overload(Expression& call,
    const std::vector<std::string>& candidates, std::size_t first_argument,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument,
    const std::string& diagnostic_name) {
  if (candidates.empty()) throw std::runtime_error("missing overload candidates");
  if (candidates.size() == 1) return candidates.front();
  std::vector<std::string> viable;
  for (const auto& target : candidates) {
    const auto& parameters = signatures.at(target).parameters;
    auto required = parameters.size();
    while (required > first_argument && !parameters.at(required - 1).default_value.kind.empty()) --required;
    if (required <= call.arguments.size() && call.arguments.size() <= parameters.size())
      viable.push_back(target);
  }
  if (viable.empty()) throw std::runtime_error(diagnostic_name + " argument count mismatch: " + call.text);
  if (viable.size() == 1) return viable.front();
  // Narrow left to right and check each expression exactly once. Agreed
  // formal types supply context; competing types require independent typing.
  for (std::size_t i = first_argument; i < call.arguments.size(); ++i) {
    auto context = signatures.at(viable.front()).parameters.at(i).type;
    for (const auto& target : viable)
      if (context != signatures.at(target).parameters.at(i).type) { context.clear(); break; }
    auto& argument = call.arguments.at(i);
    check_argument(argument, context);
    if (argument.type == "void") throw std::runtime_error("void call cannot be used as an overload argument");
    std::vector<std::string> remaining;
    for (const auto& target : viable)
      if (argument.type == signatures.at(target).parameters.at(i).type) remaining.push_back(target);
    viable = std::move(remaining);
    if (viable.empty()) throw std::runtime_error("no matching " + diagnostic_name + " argument types: " + call.text);
  }
  if (viable.size() != 1) throw std::runtime_error("ambiguous " + diagnostic_name + " call: " + call.text);
  // Ordinary call checking consumes these wrappers instead of resolving
  // renamed locals or expanding already-lowered captures a second time.
  for (std::size_t i = first_argument; i < call.arguments.size(); ++i) {
    auto& argument = call.arguments.at(i);
    Expression checked{"checked-value", "", {}, argument.type};
    checked.arguments.push_back(std::move(argument));
    argument = std::move(checked);
  }
  return viable.front();
}
}

// @spatial
// @initcheck
