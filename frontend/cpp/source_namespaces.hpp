#pragma once
#include "syntax.hpp"
#include <map>
#include <set>

namespace source_frontend {
using SourceNamespaces = std::map<std::string, std::map<std::string, std::string>>;
std::vector<std::pair<std::string, std::string>> bind_source_namespace(
    const std::string& root, const std::map<std::string, std::string>& values,
    const std::map<std::string, std::string>& types, bool type_only,
    std::set<std::string>& used_names, SourceNamespaces& namespaces);
std::string source_namespace_name(const std::string& name, const SourceNamespaces& namespaces);
void check_source_namespace_bindings(const std::vector<Function>& functions, const SourceNamespaces& namespaces);
}
