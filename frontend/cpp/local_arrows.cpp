// @koichiro
#include "local_arrows.hpp"
#include "generic_arrows.hpp"
#include <set>

namespace source_frontend {
namespace {
void references(const Expression& expression, const std::set<std::string>& parameters,
                std::set<std::string>& free_names, std::set<std::string>& member_names) {
  if ((expression.kind == "name" || expression.kind == "call") &&
      !parameters.count(expression.text)) free_names.insert(expression.text);
  if (expression.kind == "class-static-reference" && !expression.fields.empty() &&
      !parameters.count(expression.fields.front())) free_names.insert(expression.fields.front());
  if ((expression.kind == "member-call" || expression.kind == "record-field" || expression.kind == "method-shadow") &&
      !parameters.count(expression.text)) member_names.insert(expression.text);
  for (const auto& argument : expression.arguments) references(argument, parameters, free_names, member_names);
}
void block_references(const std::vector<Statement>& body, std::set<std::string> bound,
                      std::set<std::string>& free_names, std::set<std::string>& member_names) {
  // Block bindings shadow throughout the block, including their temporal dead
  // zone. Initialization/order errors remain the ordinary type checker's job.
  for (const auto& statement : body)
    if (statement.kind == "let" || statement.kind == "const") bound.insert(statement.name);
  for (const auto& statement : body) {
    if ((statement.kind == "assign" || statement.kind == "array-set" || statement.kind == "array-update" || statement.kind == "value-set" || statement.kind == "value-update") &&
        !bound.count(statement.name)) free_names.insert(statement.name);
    references(statement.value, bound, free_names, member_names);
    references(statement.index, bound, free_names, member_names);
    for (const auto& index : statement.indices) references(index, bound, free_names, member_names);
    for (const auto& step : statement.path) references(step.index, bound, free_names, member_names);
    block_references(statement.body, bound, free_names, member_names);
    // A catch binding shadows outer values only inside its handler. It is
    // not an environment dependency, even when an outer binding is in TDZ.
    auto alternative_bound = bound;
    if (statement.kind == "try") alternative_bound.insert(statement.name);
    block_references(statement.alternative, alternative_bound, free_names, member_names);
    for (const auto& branch : statement.cases) {
      references(branch.value, bound, free_names, member_names);
      block_references(branch.body, bound, free_names, member_names);
    }
  }
}
}
Expression local_arrow_reference(const Function& function) {
  std::set<std::string> parameters, free_names, member_names;
  for (const auto& parameter : function.parameters) parameters.insert(parameter.name);
  for (const auto& parameter : function.parameters) references(parameter.default_value, parameters, free_names, member_names);
  block_references(function.body, parameters, free_names, member_names);
  Expression reference{"local-function-ref", function.name, {}};
  forward_arrow_type_parameters(reference, function);
  // Keep lexical dependencies until checking the creation site. Hoisting alone
  // would incorrectly resolve a shadowed outer local as a module function.
  for (const auto& name : free_names) reference.arguments.push_back(Expression{"name", name, {}});
  for (const auto& name : member_names) reference.arguments.push_back(Expression{"method-shadow", name, {}});
  return reference;
}
}

// @spatial
// @initcheck
