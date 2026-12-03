#pragma once
#include "source_modules.hpp"

namespace source_frontend {
void publish_local_source_exports(
    const std::vector<std::pair<std::string, std::string>>& selections,
    const ParsedSource& parsed, const std::map<std::string, std::string>& globals,
    const std::map<std::string, std::size_t>& declarations,
    std::map<std::string, std::string>& exports,
    std::map<std::string, Expression>& constant_exports,
    SourceTypeExports& type_exports,
    const std::map<std::string, std::string>& imported_type_origins,
    const std::string& type_origin_prefix, bool value_only = false,
    const std::set<std::string>& overloads = {});
}
