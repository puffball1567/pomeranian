// @koichiro
#include "classes.hpp"
#include <set>

namespace source_frontend {
namespace {
bool extract_body(const std::vector<Statement>& body, ConstructorInitialization& result);
bool extract_tree(const Statement& statement, ConstructorInitialization& result) {
  if (statement.kind == "block") return extract_body(statement.body, result);
  if (statement.kind != "if" || statement.alternative.empty()) return false;
  ConstructorInitialization yes, no;
  if (!extract_body(statement.body, yes) || !extract_body(statement.alternative, no) || yes.fields != no.fields)
    return false;
  result.fields = yes.fields;
  result.value = Expression{"select", "", {statement.value, std::move(yes.value), std::move(no.value)}};
  return true;
}
bool extract_body(const std::vector<Statement>& body, ConstructorInitialization& result) {
  if (body.size() == 1 && (body.front().kind == "if" || body.front().kind == "block"))
    return extract_tree(body.front(), result);
  std::set<std::string> fields;
  Expression value{"record-new", "", {}};
  for (const auto& statement : body) {
    if (statement.kind != "value-set" || statement.name != "this" || statement.path.size() != 1 ||
        statement.path.front().field.empty() || !fields.insert(statement.path.front().field).second)
      return false;
    value.fields.push_back(statement.path.front().field);
    value.arguments.push_back(statement.value);
  }
  if (fields.empty()) return false;
  result.fields.assign(fields.begin(), fields.end());
  // A single-field decision tree needs no intermediate aggregate or field copy.
  result.value = fields.size() == 1 ? std::move(value.arguments.front()) : std::move(value);
  return true;
}
}
bool extract_constructor_initialization(const Statement& statement, ConstructorInitialization& result) {
  return extract_tree(statement, result);
}
}

// @spatial
// @initcheck
