// @koichiro
#include "default_invariants.hpp"
#include "scalar_types.hpp"
#include <charconv>
#include <cstdint>

namespace source_frontend {
namespace {

bool stronger_minimum(const std::string& candidate, const std::string& current) {
  std::int64_t left = 0;
  std::int64_t right = 0;
  const auto candidate_end = candidate.data() + candidate.size();
  const auto current_end = current.data() + current.size();
  const auto parsed_left = std::from_chars(candidate.data(), candidate_end, left);
  const auto parsed_right = std::from_chars(current.data(), current_end, right);
  return parsed_left.ec == std::errc{} && parsed_left.ptr == candidate_end &&
      parsed_right.ec == std::errc{} && parsed_right.ptr == current_end && left > right;
}

bool has_parameter_contracts(const Function& function) {
  return !function.parameter_minimums.empty() || !function.parameter_orders.empty();
}

void forward_scalar_defaults(Function& adapter) {
  auto& call = adapter.body.back().value;
  std::map<std::string, Expression> values;
  for (std::size_t i = 0; i + 1 < adapter.body.size(); ++i) {
    const auto& local = adapter.body.at(i);
    if (local.kind != "let" || !integer_type(local.type)) continue;
    const auto& value = local.value;
    if (value.kind == "literal" || value.kind == "typed-constant") {
      values.emplace(local.name, value);
    } else if (value.kind == "name") {
      const auto previous = values.find(value.text);
      values.emplace(local.name, previous == values.end() ? value : previous->second);
    }
  }
  for (auto& argument : call.arguments) {
    if (argument.kind != "name") continue;
    const auto value = values.find(argument.text);
    if (value != values.end() && argument.type == value->second.type) argument = value->second;
  }
}

}

void project_invariant_defaults(const Function& target, Function& adapter) {
  if (!has_parameter_contracts(target)) return;

  // Project conditions onto the supplied arguments. An omitted argument
  // that copies an earlier argument has the same value and contract.
  std::map<std::string, std::string> supplied;
  for (std::size_t i = 0; i < target.parameters.size(); ++i) {
    const auto& parameter = target.parameters.at(i);
    if (i < adapter.parameters.size()) {
      supplied.emplace(parameter.name, parameter.name);
    } else if (parameter.default_value.kind == "name") {
      const auto earlier = supplied.find(parameter.default_value.text);
      if (earlier != supplied.end()) supplied.emplace(parameter.name, earlier->second);
    }
  }
  for (const auto& [name, minimum] : target.parameter_minimums) {
    const auto actual = supplied.find(name);
    if (actual == supplied.end()) continue;
    auto [entry, inserted] = adapter.parameter_minimums.try_emplace(actual->second, minimum);
    if (!inserted && stronger_minimum(minimum, entry->second)) entry->second = minimum;
  }
  for (const auto& [lower, order] : target.parameter_orders) {
    const auto left = supplied.find(lower);
    const auto right = supplied.find(order.upper);
    if (left == supplied.end() || right == supplied.end() || left->second == right->second)
      continue;
    auto [entry, inserted] = adapter.parameter_orders.try_emplace(left->second, ParameterOrder{right->second, order.strict});
    if (!inserted && entry->second.upper == right->second)
      entry->second.strict = entry->second.strict || order.strict;
  }
  // The call to the original function still checks every original contract,
  // including relations involving opaque defaults or a collapsed strict order.
}

void forward_invariant_defaults(std::vector<Function>& functions) {
  std::set<std::string> contracted;
  for (const auto& function : functions)
    if (has_parameter_contracts(function)) contracted.insert(function.name);
  for (auto& function : functions)
    if (contracted.count(function.default_target)) forward_scalar_defaults(function);
}

}

// @koichiro
// @spatial
// @initcheck
