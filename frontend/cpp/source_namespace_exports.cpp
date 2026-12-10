// @koichiro
#include "source_namespace_exports.hpp"
#include <algorithm>
#include <stdexcept>

namespace source_frontend {
namespace {
void check_member(const std::string& name, const SourceNamespaceView& view) {
  if (view.values.size() + view.types.types.size() == 4096)
    throw std::runtime_error("source namespace view exceeds 4096 member bindings");
  if (std::count(name.begin(), name.end(), '.') >= 32)
    throw std::runtime_error("source namespace path exceeds 32 members");
}
}
bool SourceNamespaceViews::contains(const std::string& identity) const { return views.count(identity) != 0; }
const SourceNamespaceView& SourceNamespaceViews::at(const std::string& identity) const { return views.at(identity); }
std::string SourceNamespaceViews::define(std::size_t module,
    const std::map<std::string, std::string>& values, const std::map<std::string, Expression>& constants,
    const SourceTypeExports& types) {
  const auto identity = "$namespace_module_" + std::to_string(module);
  if (contains(identity)) return identity;
  SourceNamespaceView view;
  for (const auto& [name, target] : values) {
    if (contains(target)) {
      const auto& nested = at(target);
      for (const auto& [member, origin] : nested.values) {
        const auto path = name + "." + member;
        check_member(path, view); view.values.emplace(path, origin);
        const auto constant = nested.constants.find(member);
        if (constant != nested.constants.end()) view.constants.emplace(path, constant->second);
      }
      for (const auto& [member, type] : nested.types.types) {
        const auto path = name + "." + member;
        check_member(path, view); view.types.types.emplace(path, type);
        view.types.origins.emplace(path, nested.types.origins.at(member));
      }
    } else {
      check_member(name, view); view.values.emplace(name, target);
      const auto constant = constants.find(name);
      if (constant != constants.end()) view.constants.emplace(name, constant->second);
    }
  }
  for (const auto& [name, type] : types.types) {
    check_member(name, view); view.types.types.emplace(name, type);
    view.types.origins.emplace(name, types.origins.at(name));
  }
  views.emplace(identity, std::move(view));
  return identity;
}
std::string SourceNamespaceViews::types_only(const std::string& identity) {
  if (at(identity).values.empty()) return identity;
  const auto filtered = identity + "$types";
  if (!contains(filtered)) {
    SourceNamespaceView view; view.types = at(identity).types;
    views.emplace(filtered, std::move(view));
  }
  return filtered;
}
}

// @spatial
// @initcheck
