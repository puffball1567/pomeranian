// @koichiro
#include "class_parameter_properties.hpp"
#include "type_aliases.hpp"
#include <set>
#include <stdexcept>

namespace source_frontend {
std::vector<ClassParameterProperty> expand_class_parameter_properties(
    ClassConstructorTokens& constructor) {
  const auto& input = constructor.parameters;
  std::vector<Token> parameters{input.at(0)}, initialization;
  std::vector<ClassParameterProperty> properties;
  std::set<std::string> names;
  std::size_t start = 1;
  while (start + 1 < input.size()) {
    auto end = start;
    std::vector<std::string> closing;
    for (; end + 1 < input.size(); ++end) {
      const auto& text = input.at(end).text;
      if (closing.empty() && text == ",") break;
      if (text == "(" || text == "[" || text == "{")
        closing.push_back(text == "(" ? ")" : text == "[" ? "]" : "}");
      else if (text == ")" || text == "]" || text == "}") {
        if (closing.empty() || closing.back() != text)
          throw std::runtime_error("unbalanced constructor parameter");
        closing.pop_back();
      }
    }
    if (!closing.empty()) throw std::runtime_error("unbalanced constructor parameter");
    auto first = start;
    const auto modifier = [&](const std::string& name) {
      return first < end && input.at(first).text == name &&
          first + 1 < end && input.at(first + 1).text != ":";
    };
    if (modifier("private") || modifier("protected"))
      throw std::runtime_error("non-public constructor properties are not supported yet");
    const bool public_property = modifier("public");
    if (public_property) ++first;
    const bool readonly_property = modifier("readonly");
    if (readonly_property) ++first;
    if (public_property || readonly_property) {
      if (first + 2 >= end || !source_alias_identifier(input.at(first).text) ||
          input.at(first).text == "this" || input.at(first + 1).text != ":")
        throw std::runtime_error("constructor property requires a named typed parameter");
      const auto& name = input.at(first).text;
      if (!names.insert(name).second)
        throw std::runtime_error("duplicate constructor property: " + name);
      const auto type_start = first + 2;
      const auto type_end = alias_type_end(input, type_start);
      if (type_end > end || (type_end != end && input.at(type_end).text != "="))
        throw std::runtime_error("invalid constructor property type: " + name);
      properties.push_back({{name, {input.begin() + type_start, input.begin() + type_end}, {}}, readonly_property});
      if (properties.size() > 64) throw std::runtime_error("class field limit exceeded");
      const auto token = [&](const std::string& text) { return Token{text, input.at(first).offset}; };
      const std::vector<Token> assignment{token("this"), token("."), token(name), token("="), token(name), token(";")};
      initialization.insert(initialization.end(), assignment.begin(), assignment.end());
    }
    parameters.insert(parameters.end(), input.begin() + first, input.begin() + end);
    if (end + 1 < input.size()) parameters.push_back(input.at(end));
    start = end + 1;
  }
  parameters.push_back(input.back());
  constructor.parameters = std::move(parameters);
  constructor.body.insert(constructor.body.begin() + 1, initialization.begin(), initialization.end());
  return properties;
}
}

// @spatial
// @initcheck
