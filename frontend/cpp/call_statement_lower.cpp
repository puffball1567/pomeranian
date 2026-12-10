// @koichiro
#include "call_statement_lower.hpp"
#include "call_expressions.hpp"
#include "operators.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool call_statement_continuation(const std::string& token) {
  return token == "(" || token == "?." || token == "." || token == "?" || token == "as" || binary_precedence(token) != 0;
}

// Look ahead without parsing index expressions: speculative parsing would lift
// inline arrows twice and create spurious capture sites in the final module.
bool indexed_call_statement(const std::vector<Token>& tokens, std::size_t position) {
  if (position >= tokens.size() || tokens.at(position).text != "[") return false;
  while (position < tokens.size() && tokens.at(position).text == "[") {
    unsigned nesting = 0;
    do {
      const auto& token = tokens.at(position).text;
      if (token == "[") ++nesting;
      if (token == "]") --nesting;
      ++position;
    } while (position < tokens.size() && nesting != 0);
    if (nesting != 0) return false;
  }
  return position < tokens.size() && call_statement_continuation(value_operator(tokens, position).text);
}

// Statement-only conditional calls discard reached results. Lowering before
// type/effect checking avoids a fictitious join of void, owner or value results;
// ordinary if validation still checks boolean conditions and both call arms.
Statement lower_call_statement(Expression value, unsigned depth) {
  if (depth > 64) throw std::runtime_error("conditional call statement nesting exceeds 64");
  Statement result;
  if (value.kind == "select" && value.arguments.size() == 3) {
    result.kind = "if";
    result.value = std::move(value.arguments.at(0));
    result.body.push_back(lower_call_statement(std::move(value.arguments.at(1)), depth + 1));
    result.alternative.push_back(lower_call_statement(std::move(value.arguments.at(2)), depth + 1));
  } else if (value.kind == "binary" && (value.text == "&&" || value.text == "||") && value.arguments.size() == 2) {
    result.kind = "if";
    result.value = std::move(value.arguments.at(0));
    auto call = lower_call_statement(std::move(value.arguments.at(1)), depth + 1);
    if (value.text == "&&") result.body.push_back(std::move(call));
    else result.alternative.push_back(std::move(call));
  } else {
    if (!call_expression(value)) throw std::runtime_error("call statement requires calls in every reached value branch");
    result.kind = "discard";
    result.value = std::move(value);
  }
  return result;
}
}

// @spatial
// @initcheck
