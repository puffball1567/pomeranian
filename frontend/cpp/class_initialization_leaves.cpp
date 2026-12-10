// @koichiro
#include "classes.hpp"
#include "class_initialization_effects.hpp"
#include "class_initialization_exits.hpp"
#include <set>

namespace source_frontend {
namespace {
bool call_effect(const Statement& statement) {
  return statement.kind == "discard" || statement.kind == "class-static-write" ||
      statement.kind == "defer";
}
bool body(const std::vector<Statement>& source, ConstructorInitialization& result,
          std::vector<std::vector<Statement>>& leaves,
          const std::set<std::string>& initialized, bool handled,
          const std::set<std::string>& scoped_locals);
bool tree(const Statement& statement, ConstructorInitialization& result,
          std::vector<std::vector<Statement>>& leaves,
          const std::set<std::string>& initialized, bool handled,
          const std::set<std::string>& scoped_locals) {
  if (statement.kind == "block") return body(statement.body, result, leaves, initialized, handled, scoped_locals);
  if (statement.kind == "switch" || statement.kind == "try") {
    const bool extracted = statement.kind == "switch" ?
        extract_constructor_switch_initialization(statement, result, initialized) :
        extract_constructor_try_initialization(statement, result, initialized);
    if (!extracted) return false;
    result.value.text = std::to_string(leaves.size());
    leaves.insert(leaves.end(), result.leaves.begin(), result.leaves.end());
    result.leaves.clear(); return true;
  }
  if (statement.kind != "if" || statement.alternative.empty()) return false;
  ConstructorInitialization yes, no;
  if (!body(statement.body, yes, leaves, initialized, handled, scoped_locals) || !body(statement.alternative, no, leaves, initialized, handled, scoped_locals)) return false;
  std::set<std::string> yes_fresh, no_fresh, written;
  for (const auto& field : yes.fields) {
    written.insert(field); if (!initialized.count(field)) yes_fresh.insert(field);
  }
  for (const auto& field : no.fields) {
    written.insert(field); if (!initialized.count(field)) no_fresh.insert(field);
  }
  if (yes_fresh != no_fresh) return false;
  // Existing fields may be written in only one arm. Every selected helper
  // carries the union, returning untouched incoming values in the other arm.
  result.fields.assign(written.begin(), written.end());
  result.value = Expression{"select", "", {statement.value, std::move(yes.value), std::move(no.value)}};
  return true;
}
bool body(const std::vector<Statement>& source, ConstructorInitialization& result,
          std::vector<std::vector<Statement>>& leaves,
          const std::set<std::string>& initialized, bool handled,
          const std::set<std::string>& scoped_locals) {
  if (source.size() == 1 && (source.front().kind == "if" || source.front().kind == "block" || source.front().kind == "switch" || source.front().kind == "try"))
    return tree(source.front(), result, leaves, initialized, handled, scoped_locals);
  std::set<std::string> fields = initialized, written, locals = scoped_locals;
  for (const auto& statement : source) {
    if ((statement.kind == "let" || statement.kind == "const") && statement.name != "this") {
      locals.insert(statement.name); continue;
    }
    if (statement.name == "this" && (statement.kind == "value-set" || statement.kind == "value-update") &&
        !statement.path.empty() && !statement.path.front().field.empty()) {
      const auto& field = statement.path.front().field;
      if (!fields.count(field) && (statement.kind != "value-set" || statement.path.size() != 1)) return false;
      fields.insert(field); written.insert(field); continue;
    }
    if ((statement.kind == "assign" || statement.kind == "array-set" || statement.kind == "array-update" ||
         statement.kind == "value-set" || statement.kind == "value-update") && locals.count(statement.name)) continue;
    if (call_effect(statement)) continue;
    if (handled && constructor_abandoned_initialization(statement, fields, locals, written)) continue;
    if (statement.kind == "if" || statement.kind == "block" || statement.kind == "switch" || statement.kind == "try") {
      ConstructorInitialization nested;
      auto nested_leaves = leaves;
      if (tree(statement, nested, nested_leaves, fields, handled, locals)) {
        fields.insert(nested.fields.begin(), nested.fields.end());
        written.insert(nested.fields.begin(), nested.fields.end());
        leaves = std::move(nested_leaves); continue;
      }
    }
    if (constructor_effects({statement}, fields, locals, written, handled)) continue;
    return false;
  }
  if (written.empty()) return false;
  result.fields.assign(written.begin(), written.end());
  result.value = Expression{"constructor-leaf", std::to_string(leaves.size()), {}};
  leaves.push_back(source);
  return true;
}
}
bool extract_constructor_leaf_initialization(const Statement& statement, ConstructorInitialization& result,
                                             const std::set<std::string>& initialized, bool handled,
          const std::set<std::string>& scoped_locals) {
  ConstructorInitialization candidate;
  std::vector<std::vector<Statement>> leaves;
  if (!tree(statement, candidate, leaves, initialized, handled, scoped_locals)) return false;
  candidate.leaves = std::move(leaves); result = std::move(candidate); return true;
}
}

// @koichiro
// @spatial
// @initcheck
