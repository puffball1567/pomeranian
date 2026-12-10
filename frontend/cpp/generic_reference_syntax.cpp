// @koichiro
#include "generic_reference_syntax.hpp"

namespace source_frontend {
std::size_t generic_reference_close(const std::vector<Token>& tokens, std::size_t start) {
  if (start >= tokens.size() || tokens.at(start).text != "<") return tokens.size();
  unsigned angles = 0, braces = 0, parentheses = 0, brackets = 0;
  for (std::size_t i = start; i < tokens.size(); ++i) {
    const auto& text = tokens.at(i).text;
    // Operators cannot join top-level type arguments. In particular, do not
    // mistake ordinary relational/logical expressions for generic references.
    if (braces == 0 && parentheses == 0 && brackets == 0 &&
        (text == ";" || text == "&&" || text == "||" || text == "==" || text == "!=" ||
         text == "<=" || text == ">=" || text == "+" || text == "-" || text == "*" ||
         text == "/" || text == "%" || text == "=" || text == "!" || text == "~" || text == "^"))
      return tokens.size();
    if (text == "{") ++braces;
    else if (text == "}") { if (braces == 0) return tokens.size(); --braces; }
    else if (text == "(") ++parentheses;
    else if (text == ")") { if (parentheses == 0) return tokens.size(); --parentheses; }
    else if (text == "[") ++brackets;
    else if (text == "]") { if (brackets == 0) return tokens.size(); --brackets; }
    // Delimited type contents are opaque to outer angle matching. Fixed-array
    // extents may themselves contain relational operators.
    else if (text == "<" && braces == 0 && parentheses == 0 && brackets == 0) ++angles;
    else if (text == ">" && braces == 0 && parentheses == 0 && brackets == 0) {
      if (angles == 0) return tokens.size();
      if (--angles == 0) return braces == 0 && parentheses == 0 && brackets == 0 ? i : tokens.size();
    }
  }
  return tokens.size();
}
}

// @spatial
// @initcheck
