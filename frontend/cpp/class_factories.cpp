// @koichiro
#include "class_factories.hpp"
#include <stdexcept>

namespace source_frontend {
void append_class_factory(std::vector<Token>& output, const std::string& name,
                          const std::vector<ClassFieldTokens>& fields,
                          const ClassConstructorTokens* constructor,
                          std::size_t offset) {
  const auto token = [offset](const std::string& text) { return Token{text, offset}; };
  const auto append = [&output](const std::vector<Token>& input) {
    if (output.size() > ClassExpansionTokenLimit || input.size() > ClassExpansionTokenLimit - output.size())
      throw std::runtime_error("class expansion token limit exceeded");
    output.insert(output.end(), input.begin(), input.end());
  };
  const auto push = [&output](Token value) {
    if (output.size() >= ClassExpansionTokenLimit)
      throw std::runtime_error("class expansion token limit exceeded");
    output.push_back(std::move(value));
  };
  const auto start = output.size();
  if (constructor) {
    append({token("$class-constructor"), token("function"), token("$class_" + name)});
    append(constructor->parameters);
    append({token(":"), token(name), token("$class-fields"), token("(")});
  } else append({token("$class-function"), token("function"), token("$class_" + name), token("(")});
  // Alias stripping must retain the boundary before every generated overload.
  output.at(start).line_break_before = true;
  for (std::size_t i = 0; i < fields.size(); ++i) {
    if (i != 0) push(token(","));
    const auto& field = fields.at(i);
    append({token(field.name), token(":")}); append(field.type);
    if (!field.initializer.empty()) { push(token("=")); append(field.initializer); }
  }
  if (constructor) {
    append({token(")"), token(":"), token("void")}); append(constructor->body);
    return;
  }
  append({token(")"), token(":"), token(name), token("{"), token("return"), token("{")});
  for (std::size_t i = 0; i < fields.size(); ++i) {
    if (i != 0) push(token(","));
    push(token(fields.at(i).name));
  }
  append({token("}"), token(";"), token("}")});
}
}

// @spatial
// @initcheck
