// @koichiro
#include "namespace_declarations.hpp"
#include "namespace_data_tokens.hpp"
#include "namespace_aliases.hpp"
#include "type_aliases.hpp"
#include <set>
#include <stdexcept>

namespace source_frontend {
namespace {
std::size_t balanced_end(const std::vector<Token>& tokens, std::size_t start,
                         const std::string& open, const std::string& close) {
  if (start >= tokens.size() || tokens.at(start).text != open)
    throw std::runtime_error("expected '" + open + "' in namespace declaration");
  unsigned depth = 0;
  for (auto p = start; p < tokens.size(); ++p) {
    const auto& text = tokens.at(p).text;
    if (text == open) ++depth;
    else if (text == close && --depth == 0) return p + 1;
    if (text.empty()) break;
  }
  throw std::runtime_error("unclosed namespace function declaration");
}
std::size_t function_end(const std::vector<Token>& tokens, std::size_t name) {
  auto p = name + 1;
  if (p < tokens.size() && tokens.at(p).text == "<") p = balanced_end(tokens, p, "<", ">");
  p = balanced_end(tokens, p, "(", ")");
  if (p >= tokens.size() || tokens.at(p++).text != ":")
    throw std::runtime_error("namespace function requires a result type");
  if (p < tokens.size() && tokens.at(p).text == "void") ++p;
  else p = alias_type_end(tokens, p);
  return balanced_end(tokens, p, "{", "}");
}
}
NamespaceDeclarations expand_namespace_declarations(const std::vector<Token>& tokens,
    const std::set<std::string>& reserved_names) {
  NamespaceDeclarations result;
  std::set<std::string> used = reserved_names;
  for (const auto& token : tokens) used.insert(token.text);
  std::vector<std::string> closing, scopes;
  std::size_t ordinal = 0, blocks = 0, declarations = 0;
  SourceNamespaces kinds;
  for (std::size_t i = 0; i < tokens.size();) {
    const auto& token = tokens.at(i);
    if (closing.empty() && token.text == "namespace") {
      if (i != 0 && tokens.at(i - 1).text == "export")
        throw std::runtime_error("namespace exports require an ordinary exported wrapper");
      if (!scopes.empty() && i + 2 < tokens.size() && tokens.at(i + 2).text == "=") {
        const auto alias = parse_namespace_alias(tokens, i);
        const auto name = scopes.back() + "." + alias.name;
        if (name.size() > 256) throw std::runtime_error("namespace alias paths exceed 256 bytes");
        if (!result.alias_targets.emplace(name, alias.target).second)
          throw std::runtime_error("duplicate namespace alias: " + name);
        if (result.alias_targets.size() > 64) throw std::runtime_error("namespace aliases exceed 64 declarations");
        i = alias.end;
        continue;
      }
      if (++blocks > 256) throw std::runtime_error("namespace declaration blocks exceed 256");
      std::string scope = scopes.empty() ? "" : scopes.back();
      unsigned depth = 1;
      for (char c : scope) if (c == '.') ++depth;
      if (!scope.empty()) ++depth;
      ++i;
      while (true) {
        if (i >= tokens.size() || !source_alias_identifier(tokens.at(i).text))
          throw std::runtime_error("namespace declaration requires a named scope");
        if (!scope.empty()) scope += ".";
        scope += tokens.at(i++).text;
        if (scope.size() > 256) throw std::runtime_error("namespace paths exceed 256 bytes");
        if (depth > 16) throw std::runtime_error("namespace nesting exceeds 16 scopes");
        if (!result.names.count(scope) && result.names.size() == 64)
          throw std::runtime_error("namespace declarations exceed 64 distinct scopes");
        result.names.try_emplace(scope);
        if (i >= tokens.size() || tokens.at(i).text != ".") break;
        ++i; ++depth;
      }
      if (i >= tokens.size() || tokens.at(i++).text != "{")
        throw std::runtime_error("expected '{' in namespace declaration");
      scopes.push_back(scope);
      continue;
    }
    if (!scopes.empty()) {
      if (token.text == ";") { ++i; continue; }
      if (token.text == "}") {
        scopes.pop_back(); ++i;
        if (i < tokens.size() && tokens.at(i).text == ";") ++i;
        continue;
      }
      if (token.text == "export")
        throw std::runtime_error("namespace members use ordinary declarations; export a root wrapper");
      const bool function_member = token.text == "function";
      if ((!function_member && token.text != "type" && token.text != "const") ||
          i + 1 >= tokens.size() || !source_alias_identifier(tokens.at(i + 1).text))
        throw std::runtime_error("namespace scope requires functions, types, typed constants or nested namespaces");
      if (++declarations > 4096) throw std::runtime_error("namespace member declarations exceed 4096");
      const auto& scope = scopes.back();
      const auto name = tokens.at(i + 1).text;
      if (name.size() > 256) throw std::runtime_error("namespace function names exceed 256 bytes");
      auto& members = result.names.at(scope);
      auto found = members.find(name);
      if (found != members.end() && (!function_member || kinds.at(scope).at(name) != "function"))
        throw std::runtime_error("duplicate or conflicting namespace member: " + scope + "." + name);
      if (found == members.end()) {
        std::string target, stem = scope;
        for (char& c : stem) if (c == '.') c = '_';
        do { target = "_namespace_" + stem + "_" + name + "_" + std::to_string(ordinal++); } while (!used.insert(target).second);
        found = members.emplace(name, std::move(target)).first;
        kinds[scope].emplace(name, token.text);
      }
      const auto end = function_member ? function_end(tokens, i + 1) : namespace_data_end(tokens, i);
      if (!function_member) result.declaration_scopes.emplace(found->second, scope);
      if (token.text != "type") {
        result.tokens.push_back(Token{"$namespace-function", token.offset, true});
        result.tokens.push_back(Token{scope, token.offset});
      }
      auto function = token; function.line_break_before = true;
      result.tokens.push_back(std::move(function));
      auto identifier = tokens.at(i + 1); identifier.text = found->second;
      result.tokens.push_back(std::move(identifier));
      result.tokens.insert(result.tokens.end(), tokens.begin() + i + 2, tokens.begin() + end);
      i = end;
      if (!function_member) {
        result.tokens.push_back(Token{";", token.offset});
        if (i < tokens.size() && tokens.at(i).text == ";") ++i;
      }
      continue;
    }
    if (token.text == "(" || token.text == "[" || token.text == "{")
      closing.push_back(token.text == "(" ? ")" : token.text == "[" ? "]" : "}");
    else if (token.text == ")" || token.text == "]" || token.text == "}") {
      if (closing.empty() || closing.back() != token.text) throw std::runtime_error("unbalanced source declaration");
      closing.pop_back();
    }
    result.tokens.push_back(token); ++i;
  }
  if (!scopes.empty()) throw std::runtime_error("unclosed namespace declaration");
  for (const auto& [scope, members] : result.names) {
    (void)members;
    const auto dot = scope.rfind('.');
    if (dot != std::string::npos && result.names.at(scope.substr(0, dot)).count(scope.substr(dot + 1)))
      throw std::runtime_error("namespace conflicts with function declaration: " + scope);
  }
  // Publish relative descendant paths for qualified lookup, without inheriting
  // outer functions into a child's explicit qualified interface.
  for (const auto& [scope, members] : result.names) {
    auto parent = scope;
    while (parent.find('.') != std::string::npos) {
      parent = parent.substr(0, parent.rfind('.'));
      for (const auto& [name, target] : members) if (name.find('.') == std::string::npos)
        result.names.at(parent).emplace(scope.substr(parent.size() + 1) + "." + name, target);
    }
  }
  return result;
}
}
// @spatial
// @initcheck
// @koichiro
