// @koichiro
#include "template_literals.hpp"
#include "strings.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
TemplateText read_template_text(const std::string& source, std::size_t& position) {
  const auto start = position;
  while (position < source.size()) {
    const auto c = source.at(position);
    if (c == '\\') {
      if (position + 1 == source.size()) throw std::runtime_error("incomplete template escape");
      position += 2; continue;
    }
    const bool interpolation = c == '$' && position + 1 < source.size() && source.at(position + 1) == '{';
    if (c == '`' || interpolation) {
      const auto hex = string_literal_hex("`" + source.substr(start, position - start) + "`", true);
      position += interpolation ? 2 : 1;
      return {hex, interpolation};
    }
    ++position;
  }
  throw std::runtime_error("unterminated template text at byte " + std::to_string(start));
}

void lower_template_literal(Expression& expression) {
  std::vector<Expression> parts;
  for (auto& argument : expression.arguments) {
    Expression part;
    if (argument.type == "string") part = std::move(argument);
    else if (integer_type(argument.type)) {
      part = Expression{"string-from-integer", "", {argument}, "string"};
      check_string_operation(part);
    } else if (argument.type == "bool") {
      part = Expression{"select", "", {argument,
          Expression{"string-literal", "74727565", {}, "string"},
          Expression{"string-literal", "66616c7365", {}, "string"}}, "string"};
    } else throw std::runtime_error("template interpolation requires a string, integer or boolean value");
    if (part.kind != "string-literal" || !part.text.empty()) parts.push_back(std::move(part));
  }
  if (parts.empty()) { expression = Expression{"string-literal", "", {}, "string"}; return; }
  // Pairwise concatenation avoids a linearly deep tree of copied prefixes.
  // Each existing string-concat operation evaluates left before right once.
  while (parts.size() > 1) {
    std::vector<Expression> next;
    for (std::size_t i = 0; i < parts.size(); i += 2) {
      if (i + 1 == parts.size()) next.push_back(std::move(parts.at(i)));
      else next.push_back(Expression{"string-concat", "", {parts.at(i), parts.at(i + 1)}, "string"});
    }
    parts = std::move(next);
  }
  expression = std::move(parts.front());
}
}

// @spatial
// @initcheck
