#pragma once
#include "type_aliases.hpp"
#include <functional>
#include <stdexcept>

namespace source_frontend {
// A parser/materializer requests a declaration, never a guessed placeholder
// type or value. The iterative resolver handles the dependency before retrying.
struct ModuleDependency : std::runtime_error {
  bool constant;
  std::string name;
  ModuleDependency(bool value, const std::string& identifier)
      : std::runtime_error(std::string(value ? "unresolved module constant: " : "unresolved type alias: ") + identifier),
        constant(value), name(identifier) {}
};
AliasModule resolve_module_declarations(const std::vector<Token>& tokens, unsigned pointer_bits,
    const std::string& data_model, const std::function<Function(const AliasModule&)>& parse_constant,
    const std::set<std::string>& class_names = {},
    const std::set<std::string>& imported_names = {},
    const std::map<std::string, Expression>& imported_constants = {},
    const std::map<std::string, std::string>& imported_types = {}, const SourceNamespaces& namespaces = {},
    const std::map<std::string, std::string>& declaration_scopes = {},
    const std::string& native_struct_scope = "");
}
