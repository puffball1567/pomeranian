// @koichiro
#include "source_namespaces.hpp"
#include "namespace_lookup.hpp"
#include <stdexcept>

namespace source_frontend {
std::vector<std::pair<std::string, std::string>> bind_source_namespace(
    const std::string& root, const std::map<std::string, std::string>& values,
    const std::map<std::string, std::string>& types, bool type_only,
    std::set<std::string>& used_names, SourceNamespaces& namespaces) {
  std::size_t count = 0;
  for (const auto& entry : namespaces) count += entry.second.size();
  if (namespaces.count(root)) throw std::runtime_error("duplicate source namespace: " + root);
  std::set<std::string> members;
  for (const auto& entry : types) members.insert(entry.first);
  if (!type_only) for (const auto& entry : values) members.insert(entry.first);
  if (members.size() > 4096 - count) throw std::runtime_error("source namespace imports exceed 4096 member bindings");
  std::map<std::string, std::string> aliases;
  std::vector<std::pair<std::string, std::string>> selections;
  std::size_t ordinal = 0;
  for (const auto& member : members) {
    std::string alias;
    do { alias = "_source_namespace_" + std::to_string(ordinal++); } while (!used_names.insert(alias).second);
    aliases.emplace(member, alias);
    selections.emplace_back(member, alias);
  }
  namespaces.emplace(root, std::move(aliases));
  return selections;
}
std::string source_namespace_name(const std::string& name, const SourceNamespaces& namespaces) {
  const auto dot = name.find('.');
  if (dot == std::string::npos) return name;
  const auto root = namespaces.find(name.substr(0, dot));
  if (root == namespaces.end()) throw std::runtime_error("unknown source namespace: " + name.substr(0, dot));
  const auto member = root->second.find(name.substr(dot + 1));
  if (member == root->second.end()) throw std::runtime_error("source namespace member is not exported: " + name);
  return member->second;
}
namespace {
void check_binding(const std::string& name, const SourceNamespaces& namespaces) {
  if (namespaces.count(name)) throw std::runtime_error("source namespace cannot be shadowed in this profile: " + name);
}
void check_statements(const std::vector<Statement>& body, const SourceNamespaces& namespaces) {
  for (const auto& statement : body) {
    if (statement.kind == "let" || statement.kind == "const" || statement.kind == "try")
      check_binding(statement.name, namespaces);
    check_statements(statement.body, namespaces);
    check_statements(statement.alternative, namespaces);
    for (const auto& arm : statement.cases) check_statements(arm.body, namespaces);
  }
}
}
void check_source_namespace_bindings(const std::vector<Function>& functions, const SourceNamespaces& namespaces) {
  if (namespaces.empty()) return;
  for (const auto& function : functions) {
    const auto visible = namespace_visible_scopes(namespaces, function.declaration_namespace);
    check_binding(function.name, visible);
    for (const auto& parameter : function.type_parameters) check_binding(parameter, visible);
    for (const auto& parameter : function.parameters) check_binding(parameter.name, visible);
    check_statements(function.body, visible);
  }
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
