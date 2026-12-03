#pragma once
#include "type_aliases.hpp"

namespace source_frontend {
// Local names disappear after parsing. Only their canonical types enter KIR.
class LocalTypeAliases {
  std::vector<std::map<std::string, std::string>> scopes;
  std::size_t declarations = 0;
  std::size_t bytes = 0;
  bool resolving = false;
public:
  void enter();
  void leave();
  bool contains(const std::string& name) const;
  std::string resolve(const std::string& name) const;
  void begin(const std::string& name, const AliasModule& module,
      const std::set<std::string>& parameters);
  void finish(const std::string& name, const std::string& type);
  void check_expansion(const std::string& type) const;
  bool mentions(const std::vector<Token>& tokens) const;
  AliasModule overlay(const AliasModule& module) const;
};
}
