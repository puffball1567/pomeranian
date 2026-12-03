#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Newlines are trivia, not inserted semicolons. Call only after parsing a
// complete statement, declaration or record member; expressions keep spanning
// lines and loop-header separators remain explicit.
inline bool implicit_terminator(const std::vector<Token>& tokens, std::size_t position) {
  return position > 0 && position < tokens.size() &&
      (tokens.at(position).text.empty() || tokens.at(position).text == "}" ||
       tokens.at(position).line_break_before);
}
}
