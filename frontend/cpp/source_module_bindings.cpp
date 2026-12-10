// @koichiro
#include "source_modules.hpp"
#include "namespace_declarations.hpp"
#include "namespace_lookup.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
using Names = std::set<std::string>;
using Globals = std::map<std::string, std::string>;
using Captures = std::map<std::string, Names>;
void collect_expression(const Expression& e, const Names& locals, Captures& captures, bool& changed) {
  if (e.kind == "local-function-ref") for (const auto& dependency : e.arguments) {
    if (dependency.kind != "name" || !locals.count(dependency.text)) continue;
    changed = captures[e.text].insert(dependency.text).second || changed;
    if (captures[e.text].size() > 64) throw std::runtime_error("module capture context exceeds 64 names");
  }
  for (const auto& a : e.arguments) collect_expression(a, locals, captures, changed);
}
void collect_body(const std::vector<Statement>& statements, Names locals, Captures& captures, bool& changed) {
  for (const auto& s : statements) if (s.kind == "let" || s.kind == "const") locals.insert(s.name);
  for (const auto& s : statements) {
    collect_expression(s.value, locals, captures, changed); collect_expression(s.index, locals, captures, changed);
    for (const auto& i : s.indices) collect_expression(i, locals, captures, changed);
    for (const auto& p : s.path) collect_expression(p.index, locals, captures, changed);
    collect_body(s.body, locals, captures, changed);
    auto handler = locals;
    if (s.kind == "try") handler.insert(s.name);
    collect_body(s.alternative, handler, captures, changed);
    for (const auto& c : s.cases) { collect_expression(c.value, locals, captures, changed); collect_body(c.body, locals, captures, changed); }
  }
}
Captures lexical_captures(const std::vector<Function>& functions) {
  Captures captures;
  for (std::size_t pass = 0; pass <= functions.size(); ++pass) {
    bool changed = false;
    for (const auto& f : functions) {
      auto locals = captures[f.name];
      for (const auto& p : f.parameters) locals.insert(p.name);
      for (const auto& p : f.parameters) collect_expression(p.default_value, locals, captures, changed);
      collect_body(f.body, locals, captures, changed);
    }
    if (!changed) return captures;
  }
  throw std::runtime_error("module capture context did not converge");
}
void expression(Expression& e, const Names& locals, const Globals& globals) {
  if (e.kind == "member-call" || e.kind == "record-field") {
    const auto target = globals.find(e.text);
    if (target != globals.end()) e.method_lookup = target->second;
  }
  if ((e.kind == "name" || e.kind == "call" || e.kind == "local-function-ref") && !locals.count(e.text)) {
    const auto target = globals.find(e.text);
    if (target != globals.end()) e.text = target->second;
  }
  // Field names, record keys and method selectors are not module identifiers.
  for (auto& a : e.arguments) expression(a, locals, globals);
}
void body(std::vector<Statement>& statements, Names locals, const Globals& globals) {
  // Match the checker's block-wide temporal dead zone before binding names.
  for (const auto& s : statements) if (s.kind == "let" || s.kind == "const") locals.insert(s.name);
  for (auto& s : statements) {
    expression(s.value, locals, globals); expression(s.index, locals, globals);
    for (auto& target : s.koichiro_call_targets) expression(target, locals, globals);
    for (auto& i : s.indices) expression(i, locals, globals);
    for (auto& p : s.path) expression(p.index, locals, globals);
    body(s.body, locals, globals);
    auto handler = locals;
    if (s.kind == "try") handler.insert(s.name);
    body(s.alternative, handler, globals);
    for (auto& c : s.cases) { expression(c.value, locals, globals); body(c.body, locals, globals); }
  }
}
}
void bind_namespace_function_references(std::vector<Function>& functions,
                                       const SourceNamespaces& scopes) {
  if (scopes.empty()) return;
  const auto captures = lexical_captures(functions);
  for (auto& f : functions) {
    if (f.declaration_namespace.empty()) continue;
    if (f.value_method) throw std::runtime_error("namespace extension methods are not supported yet");
    const auto globals = namespace_visible_members(scopes, f.declaration_namespace);
    auto locals = captures.at(f.name);
    for (const auto& p : f.parameters) locals.insert(p.name);
    for (auto& p : f.parameters) expression(p.default_value, locals, globals);
    expression(f.constant_value, {}, globals);
    body(f.body, locals, globals);
    f.declaration_namespace.clear();
  }
}
void bind_namespace_expression(Expression& value, const SourceNamespaces& scopes,
                               const std::string& context) {
  if (!context.empty()) expression(value, {}, namespace_visible_members(scopes, context));
}
void bind_source_module(std::vector<Function>& functions, const Globals& globals) {
  // A lifted arrow may capture a local with the same spelling as an import.
  // Resolve its creation-site context before rewriting its hoisted body.
  const auto captures = lexical_captures(functions);
  for (auto& f : functions) {
    auto locals = captures.at(f.name);
    for (const auto& p : f.parameters) locals.insert(p.name);
    for (auto& p : f.parameters) expression(p.default_value, locals, globals);
    expression(f.constant_value, {}, globals);
    body(f.body, locals, globals);
    if (f.value_method && !f.class_member) f.value_method_name = globals.at(f.name);
    f.name = globals.at(f.name);
  }
}
}

// @spatial
// @initcheck
