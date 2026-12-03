// @kenbi
#include "constant_extents.hpp"
#include "module_resolution.hpp"
#include "module_constants.hpp"
#include "operators.hpp"
#include <stdexcept>

namespace source_frontend {

namespace {
void require_dependencies(const Expression& value, const AliasModule& module,
                          checking::Signatures& signatures) {
  // Resolve even dormant branches before folding. Local bindings cannot
  // influence a type's shape; only module constants enter this environment.
  if (value.kind == "name" || value.kind == "class-static-reference" || value.kind == "call") {
    const auto found = module.constants.find(value.text);
    if (found != module.constants.end()) {
      const auto& constant = found->second;
      // Copy only referenced values, not every aggregate/string constant for
      // every type extent in a module.
      signatures.emplace(value.text, checking::Signature{{}, constant.type, false, {}, true, constant});
    } else if (value.kind != "call") throw ModuleDependency(true, value.text);
    else if (module.runtime_names.count(value.text))
      throw std::runtime_error("array length cannot call a runtime function: " + value.text);
  }
  if (value.kind == "member-call") {
    const auto& lookup = value.method_lookup.empty() ? value.text : value.method_lookup;
    if (module.runtime_names.count(lookup) || module.runtime_names.count(value.text))
      throw std::runtime_error("array length cannot call a runtime method: " + value.text);
  }
  for (const auto& argument : value.arguments) require_dependencies(argument, module, signatures);
}
}
std::vector<Token> extent_tokens(const std::vector<Token>& tokens, std::size_t& position,
                                const std::string& closing) {
  std::vector<Token> result;
  std::vector<std::string> nested;
  while (position < tokens.size()) {
    const auto& token = tokens.at(position);
    const auto operation = value_operator(tokens, position);
    const bool angle_operator = closing == ">" && operation.tokens > 1 &&
        (operation.text == ">>" || operation.text == ">=");
    if (nested.empty() && token.text == closing && !angle_operator) {
      if (result.empty()) throw std::runtime_error("array length requires a constant expression");
      result.push_back(Token{"", token.offset});
      ++position; return result;
    }
    if (token.text.empty() || token.text == ";") break;
    if (token.text == "(" || token.text == "[" || token.text == "{") {
      if (nested.size() == 128) throw std::runtime_error("array length nesting limit exceeded");
      nested.push_back(token.text == "(" ? ")" : token.text == "[" ? "]" : "}");
    } else if (token.text == ")" || token.text == "]" || token.text == "}") {
      if (nested.empty() || nested.back() != token.text)
        throw std::runtime_error("unbalanced array length expression");
      nested.pop_back();
    }
    if (angle_operator) {
      for (std::size_t i = 0; i < operation.tokens; ++i) result.push_back(tokens.at(position++));
    } else { result.push_back(token); ++position; }
  }
  throw std::runtime_error("expected '" + closing + "' after array length expression");
}
std::string constant_extent(const std::vector<Token>& tokens, const AliasModule& module, unsigned depth,
                            const std::string& namespace_scope) {
  if (depth > 32) throw std::runtime_error("array length type-expression nesting limit exceeded");
  auto value = parse_extent_expression(tokens, module, depth, namespace_scope);
  checking::Signatures signatures;
  require_dependencies(value, module, signatures);
  module_constant_dependencies(value, signatures);
  return check_constant_extent_value(std::move(value), signatures);
}
}

// @kenbi file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
