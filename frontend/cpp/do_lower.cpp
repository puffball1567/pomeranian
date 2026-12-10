// @koichiro
#include "syntax.hpp"

namespace source_frontend {
Statement lower_do(Expression condition, std::vector<Statement> body,
                   std::size_t ordinal) {
  // Short-circuit the first condition test. Clear the flag before entering
  // the user's scope, so continue tests the condition and break skips it.
  const auto first = "$do_first_" + std::to_string(ordinal);
  Statement flag; flag.kind = "let"; flag.name = first; flag.type = "bool";
  flag.value = Expression{"boolean", "true", {}};
  Statement clear; clear.kind = "assign"; clear.name = first;
  clear.value = Expression{"boolean", "false", {}};
  Statement user_body; user_body.kind = "block"; user_body.body = body;
  Statement loop; loop.kind = "while";
  loop.value = Expression{"binary", "||", {Expression{"name", first, {}}, condition}};
  loop.body = {clear, user_body};
  Statement result; result.kind = "block"; result.body = {flag, loop};
  return result;
}
}

// @spatial
// @initcheck
