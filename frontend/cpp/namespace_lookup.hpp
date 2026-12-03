#pragma once
#include "source_namespaces.hpp"

namespace source_frontend {
std::map<std::string, std::string> namespace_visible_members(
    const SourceNamespaces& scopes, const std::string& context);
std::string namespace_reference_scope(const SourceNamespaces& scopes,
    const std::string& context, const std::string& root);
SourceNamespaces namespace_visible_scopes(const SourceNamespaces& scopes,
    const std::string& context);
std::string namespace_member_name(const std::string& name, const SourceNamespaces& scopes,
    const std::string& context);
}
