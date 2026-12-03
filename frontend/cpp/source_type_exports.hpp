#pragma once
#include "source_modules.hpp"

namespace source_frontend {
void publish_source_type(const std::string& name, const std::string& type, const std::string& origin,
    const std::map<std::string, std::string>& value_exports,
    SourceTypeExports& type_exports);
void publish_local_source_type(const std::string& local, const std::string& published,
    const ParsedSource& parsed, const std::map<std::string, std::string>& imported_origins,
    const std::string& origin_prefix, const std::map<std::string, std::string>& value_exports,
    SourceTypeExports& type_exports);
}
