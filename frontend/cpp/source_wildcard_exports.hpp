#pragma once
#include "source_modules.hpp"

namespace source_frontend {
struct SourceWildcardExport {
  std::string origin, type;
  bool is_type = false, has_constant = false;
  Expression constant;
};
struct SourceWildcardExports {
  std::map<std::string, SourceWildcardExport> names;
  std::set<std::string> ambiguous;
};
void collect_wildcard_source_exports(const std::map<std::string, std::string>& values,
    const std::map<std::string, Expression>& constants, const SourceTypeExports& types,
    bool type_only, SourceWildcardExports& candidates);
void publish_wildcard_source_exports(const SourceWildcardExports& candidates,
    std::map<std::string, std::string>& values, std::map<std::string, Expression>& constants,
    SourceTypeExports& types);
}
