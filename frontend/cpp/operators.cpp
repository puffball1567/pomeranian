// @koichiro
#include "operators.hpp"

namespace source_frontend {
// Type readers consume individual closing angles. Value readers reconstruct
// only adjacent source bytes, never punctuation separated by trivia. Synthetic
// tokens already carrying a complete operator remain valid without rewriting.
ValueOperator value_operator(const std::vector<Token>& tokens, std::size_t position) {
  if (position >= tokens.size()) return {"", 0};
  ValueOperator result{tokens.at(position).text, 1};
  if (result.text != ">") return result;
  const auto adjacent = [&](std::size_t next, const std::string& text) {
    return next < tokens.size() && tokens.at(next).text == text &&
        tokens.at(next).offset > tokens.at(next - 1).offset &&
        tokens.at(next).offset - tokens.at(next - 1).offset == tokens.at(next - 1).text.size() &&
        !tokens.at(next).line_break_before;
  };
  if (adjacent(position + 1, ">")) {
    result = {">>", 2};
    if (adjacent(position + 2, "=")) result = {">>=", 3};
  } else if (adjacent(position + 1, "=")) result = {">=", 2};
  return result;
}

// TS/C++ grouping, with fixed-width integer semantics supplied by KIR.
int binary_precedence(const std::string& op) {
  if (op == "||" || op == "??") return 1;
  if (op == "&&") return 2;
  if (op == "|") return 3;
  if (op == "^") return 4;
  if (op == "&") return 5;
  if (op == "==" || op == "!=" || op == "===" || op == "!==") return 6;
  if (op == "<" || op == ">" || op == "<=" || op == ">=") return 7;
  if (op == "<<" || op == ">>") return 8;
  if (op == "+" || op == "-") return 9;
  if (op == "*" || op == "/" || op == "%") return 10;
  return 0;
}
bool integer_binary(const std::string& op) {
  return op == "+" || op == "-" || op == "*" || op == "/" || op == "%" ||
         op == "&" || op == "|" || op == "^" || op == "<<" || op == ">>";
}
bool compound_assignment(const std::string& op) {
  return op == "?" "?=" || op == "&&=" || op == "||=" ||
         (op.size() >= 2 && op.back() == '=' && integer_binary(op.substr(0, op.size() - 1)));
}
}

// @spatial
// @initcheck
