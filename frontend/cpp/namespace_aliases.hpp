#pragma once
#include "source_namespaces.hpp"

namespace source_frontend {
struct NamespaceAliases {
  std::vector<Token> tokens;
  std::map<std::string, std::string> targets;
};
struct NamespaceAliasDeclaration {
  std::string name;
  std::string target;
  std::size_t end;
};
NamespaceAliasDeclaration parse_namespace_alias(const std::vector<Token>& tokens,
                                               std::size_t start);
NamespaceAliases collect_namespace_aliases(const std::vector<Token>& tokens);
void bind_namespace_aliases(const std::map<std::string, std::string>& targets,
    SourceNamespaces& namespaces, const std::set<std::string>& imported_names);
}
