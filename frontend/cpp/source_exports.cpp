// @koichiro
#include "source_exports.hpp"
#include "source_type_exports.hpp"
#include <stdexcept>

namespace source_frontend {
void publish_local_source_exports(
    const std::vector<std::pair<std::string, std::string>>& selections,
    const ParsedSource& parsed, const std::map<std::string, std::string>& globals,
    const std::map<std::string, std::size_t>& declarations,
    std::map<std::string, std::string>& exports,
    std::map<std::string, Expression>& constant_exports,
    SourceTypeExports& type_exports,
    const std::map<std::string, std::string>& imported_type_origins,
    const std::string& type_origin_prefix, bool value_only, const std::set<std::string>& overloads) {
  std::set<std::string> unsupported;
  for (const auto& function : parsed.functions)
    if (function.class_member ||
        function.class_constructor || !function.foreign_cpp.empty()) unsupported.insert(function.name);
  for (const auto& [local, published] : selections) {
    const auto target = globals.find(local);
    const auto type = parsed.source_types.find(local);
    if (!value_only && type != parsed.source_types.end()) {
      if (target != globals.end()) throw std::runtime_error("ambiguous type/value source export: " + local);
      publish_local_source_type(local, published, parsed, imported_type_origins, type_origin_prefix, exports, type_exports);
      continue;
    }
    if (target == globals.end() || (!value_only && parsed.declared_types.count(local)))
      throw std::runtime_error(std::string(value_only ? "default source export requires a module function or constant: " :
          "local source export requires a module function, constant or type alias: ") + local);
    const auto declaration = declarations.find(local);
    if (declaration != declarations.end() && declaration->second != 1 && !overloads.count(local))
      throw std::runtime_error("ambiguous local source export: " + local);
    if (unsupported.count(local))
      throw std::runtime_error("local source export requires a plain source function or constant: " + local);
    if (type_exports.types.count(published) || !exports.emplace(published, target->second).second)
      throw std::runtime_error("duplicate or conflicting local source export: " + published);
    const auto value = parsed.local_export_constants.find(local);
    if (value != parsed.local_export_constants.end()) constant_exports.emplace(published, value->second);
  }
}
}

// @spatial
// @initcheck
