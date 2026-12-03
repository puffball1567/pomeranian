#pragma once
#include "source_namespaces.hpp"

namespace source_frontend {
struct NamespaceDeclarations {
  std::vector<Token> tokens;
  SourceNamespaces names;
  std::map<std::string, std::string> declaration_scopes = {};
  std::map<std::string, std::string> alias_targets = {};
};
// Namespace declarations introduce static function scopes, never runtime objects.
NamespaceDeclarations expand_namespace_declarations(const std::vector<Token>& tokens,
    const std::set<std::string>& reserved_names = {});
void bind_namespace_function_references(std::vector<Function>& functions,
                                       const SourceNamespaces& scopes);
void bind_namespace_expression(Expression& expression, const SourceNamespaces& scopes,
                               const std::string& context);
}
