// @koichiro
#include "namespace_aliases.hpp"
#include "terminators.hpp"
#include "type_aliases.hpp"
#include <stdexcept>

namespace source_frontend {
NamespaceAliasDeclaration parse_namespace_alias(const std::vector<Token>& tokens, std::size_t start) {
  if (start + 2 >= tokens.size() || tokens.at(start).text != "namespace" ||
      !source_alias_identifier(tokens.at(start + 1).text) || tokens.at(start + 2).text != "=")
    throw std::runtime_error("expected namespace alias declaration");
  const auto name = tokens.at(start + 1).text;
  if (name.size() > 256) throw std::runtime_error("namespace alias names exceed 256 bytes");
  auto i = start + 3;
  std::string target;
  unsigned components = 0;
  while (true) {
    if (i >= tokens.size() || (!source_alias_identifier(tokens.at(i).text) &&
        !(components != 0 && tokens.at(i).text == "default")))
      throw std::runtime_error("namespace alias requires a namespace path");
    if (++components > 32) throw std::runtime_error("namespace alias path exceeds 32 components");
    if (!target.empty()) target += ".";
    target += tokens.at(i++).text;
    if (target.size() > 256) throw std::runtime_error("namespace alias paths exceed 256 bytes");
    if (i >= tokens.size() || tokens.at(i).text != ".") break;
    ++i;
  }
  if (i < tokens.size() && tokens.at(i).text == ";") ++i;
  else if (!implicit_terminator(tokens, i))
    throw std::runtime_error("expected namespace alias terminator");
  return {name, std::move(target), i};
}
NamespaceAliases collect_namespace_aliases(const std::vector<Token>& tokens) {
  NamespaceAliases result;
  std::vector<std::string> closing;
  for (std::size_t i = 0; i < tokens.size();) {
    const auto& token = tokens.at(i);
    if (closing.empty() && token.text == "namespace" && i + 2 < tokens.size() &&
        source_alias_identifier(tokens.at(i + 1).text) && tokens.at(i + 2).text == "=") {
      if (i != 0 && tokens.at(i - 1).text == "export")
        throw std::runtime_error("namespace aliases require ordinary root export wrappers");
      const auto alias = parse_namespace_alias(tokens, i);
      if (result.targets.size() == 64) throw std::runtime_error("namespace aliases exceed 64 declarations");
      if (!result.targets.emplace(alias.name, alias.target).second)
        throw std::runtime_error("duplicate namespace alias: " + alias.name);
      i = alias.end;
      continue;
    }
    if (token.text == "(" || token.text == "[" || token.text == "{")
      closing.push_back(token.text == "(" ? ")" : token.text == "[" ? "]" : "}");
    else if (token.text == ")" || token.text == "]" || token.text == "}") {
      if (closing.empty() || closing.back() != token.text)
        throw std::runtime_error("unbalanced namespace alias declaration");
      closing.pop_back();
    }
    result.tokens.push_back(token); ++i;
  }
  return result;
}
}
// @spatial
// @initcheck
// @koichiro
