#pragma once
#include "syntax.hpp"
#include "source_namespaces.hpp"
#include <map>
#include <set>

namespace source_frontend {
struct AliasModule {
  std::vector<Token> tokens;
  std::map<std::string, std::string> types;
  std::map<std::string, Expression> constants;
  std::set<std::string> declared_types;
  std::set<std::string> runtime_names;
  std::set<std::string> class_names = {};
  std::map<std::string, std::string> class_qualifiers = {};
  SourceNamespaces namespaces = {};
  std::string declaration_namespace = {};
  std::set<std::string> lexical_type_names = {};
  std::string native_struct_scope = {};
};
bool source_alias_identifier(const std::string& name);
std::size_t alias_type_end(const std::vector<Token>& tokens, std::size_t start);
std::string resolve_alias_declaration(const std::vector<Token>& tokens, const AliasModule& module,
    const std::string& namespace_scope = "");
AliasModule resolve_type_aliases(const std::vector<Token>& tokens, unsigned pointer_bits = 0, const std::string& data_model = "",
    const std::map<std::string, Expression>& constants = {},
    const std::set<std::string>& runtime_names = {}, const std::set<std::string>& class_names = {},
    const std::map<std::string, std::string>& imported_types = {}, const SourceNamespaces& namespaces = {},
    const std::map<std::string, std::string>& declaration_scopes = {}, const std::string& native_struct_scope = "");
}
