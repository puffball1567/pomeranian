// @koichiro
#include "namespace_lookup.hpp"
#include "type_aliases.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
std::string parent_scope(const std::string& scope) {
  const auto dot = scope.rfind('.');
  return dot == std::string::npos ? "" : scope.substr(0, dot);
}
std::set<std::string> child_scopes(const SourceNamespaces& scopes, const std::string& context) {
  std::set<std::string> names;
  const auto prefix = context + ".";
  for (const auto& [scope, unused] : scopes) {
    (void)unused;
    if (scope.rfind(prefix, 0) != 0) continue;
    const auto child = scope.substr(prefix.size());
    if (child.find('.') == std::string::npos) names.insert(child);
  }
  return names;
}
}
std::map<std::string, std::string> namespace_visible_members(
    const SourceNamespaces& scopes, const std::string& context) {
  std::map<std::string, std::string> functions;
  std::set<std::string> hidden;
  for (auto scope = context; !scope.empty(); scope = parent_scope(scope)) {
    for (const auto& [name, target] : scopes.at(scope))
      if (name.find('.') == std::string::npos && !hidden.count(name)) functions.emplace(name, target);
    const auto children = child_scopes(scopes, scope);
    hidden.insert(children.begin(), children.end());
  }
  return functions;
}
std::string namespace_reference_scope(const SourceNamespaces& scopes,
    const std::string& context, const std::string& root) {
  for (auto scope = context; !scope.empty(); scope = parent_scope(scope)) {
    const auto child = scope + "." + root;
    if (scopes.count(child)) return child;
  }
  return scopes.count(root) ? root : "";
}
SourceNamespaces namespace_visible_scopes(const SourceNamespaces& scopes,
    const std::string& context) {
  SourceNamespaces visible;
  for (const auto& [name, unused] : scopes) {
    (void)unused;
    if (name.find('.') == std::string::npos) visible.try_emplace(name);
  }
  for (auto scope = context; !scope.empty(); scope = parent_scope(scope))
    for (const auto& child : child_scopes(scopes, scope)) visible.try_emplace(child);
  return visible;
}
std::string namespace_member_name(const std::string& name, const SourceNamespaces& scopes,
    const std::string& context) {
  const auto dot = name.find('.');
  if (dot == std::string::npos) {
    for (auto scope = context; !scope.empty(); scope = parent_scope(scope)) {
      const auto found = scopes.at(scope).find(name);
      if (found != scopes.at(scope).end()) return found->second;
      if (child_scopes(scopes, scope).count(name))
        throw std::runtime_error("namespace is not a value or type: " + name);
    }
    return name;
  }
  if (!source_alias_identifier(name.substr(0, dot))) return name;
  const auto scope = namespace_reference_scope(scopes, context, name.substr(0, dot));
  if (scope.empty()) return source_namespace_name(name, scopes);
  const auto& members = scopes.at(scope);
  const auto found = members.find(name.substr(dot + 1));
  if (found == members.end()) throw std::runtime_error("unknown qualified namespace member: " + name);
  return found->second;
}
}
// @spatial
// @initcheck
// @koichiro
