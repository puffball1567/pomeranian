// @koichiro
#include "source_wildcard_exports.hpp"
#include "source_type_exports.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool collect(const std::string& name, const std::string& origin, bool is_type, SourceWildcardExports& candidates) {
  const auto found = candidates.names.find(name);
  if (found != candidates.names.end()) {
    if (found->second.origin != origin || found->second.is_type != is_type) candidates.ambiguous.insert(name);
    return false;
  }
  if (candidates.names.size() == 4096) throw std::runtime_error("source wildcard exports exceed 4096 distinct names");
  SourceWildcardExport entry;
  entry.origin = origin; entry.is_type = is_type;
  candidates.names.emplace(name, std::move(entry));
  return true;
}
}
void collect_wildcard_source_exports(const std::map<std::string, std::string>& values,
    const std::map<std::string, Expression>& constants, const SourceTypeExports& types,
    bool type_only, SourceWildcardExports& candidates) {
  if (!type_only) for (const auto& [name, target] : values) {
    if (name == "default") continue;
    if (!collect(name, target, false, candidates)) continue;
    const auto value = constants.find(name);
    if (value != constants.end()) {
      auto& entry = candidates.names.at(name);
      entry.has_constant = true; entry.constant = value->second;
    }
  }
  for (const auto& [name, type] : types.types)
    if (name != "default" && collect(name, types.origins.at(name), true, candidates)) candidates.names.at(name).type = type;
}
void publish_wildcard_source_exports(const SourceWildcardExports& candidates,
    std::map<std::string, std::string>& values, std::map<std::string, Expression>& constants,
    SourceTypeExports& types) {
  for (const auto& [name, entry] : candidates.names) {
    // Every explicit publication wins over stars, regardless of source order.
    if (values.count(name) || types.types.count(name)) continue;
    if (candidates.ambiguous.count(name)) throw std::runtime_error("ambiguous source wildcard export: " + name);
    if (entry.is_type) publish_source_type(name, entry.type, entry.origin, values, types);
    else {
      values.emplace(name, entry.origin);
      if (entry.has_constant) constants.emplace(name, entry.constant);
    }
  }
}
}

// @spatial
// @initcheck
