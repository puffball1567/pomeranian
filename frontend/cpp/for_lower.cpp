// @koichiro
#include "syntax.hpp"

namespace source_frontend {
Statement lower_for(std::vector<Statement> initializer, Expression condition,
                    std::vector<Statement> update, std::vector<Statement> body,
                    std::size_t ordinal) {
  // Execute the update at the next iteration's head, except on first entry.
  // This preserves continue/break/return without rewriting jumps in nested
  // loops, and keeps update expressions outside the user's body scope.
  const auto first = "$for_first_" + std::to_string(ordinal);
  Statement flag; flag.kind = "let"; flag.name = first; flag.type = "bool";
  flag.value = Expression{"boolean", "true", {}};
  initializer.push_back(flag);
  Statement clear; clear.kind = "assign"; clear.name = first;
  clear.value = Expression{"boolean", "false", {}};
  Statement advance; advance.kind = "if"; advance.value = Expression{"name", first, {}};
  advance.body.push_back(clear); advance.alternative = update;
  Statement stop; stop.kind = "break";
  Statement guard; guard.kind = "if";
  guard.value = Expression{"unary", "!", {condition}}; guard.body.push_back(stop);
  Statement user_body; user_body.kind = "block"; user_body.body = body;
  Statement loop; loop.kind = "while"; loop.value = Expression{"boolean", "true", {}};
  loop.body = {advance, guard, user_body};
  loop.loop_body_start = 2;
  initializer.push_back(loop);
  Statement result; result.kind = "block"; result.body = initializer;
  return result;
}
}

// @spatial
// @initcheck
