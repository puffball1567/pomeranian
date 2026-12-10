// @koichiro
#include "classes.hpp"

namespace source_frontend {
namespace {
bool split(Statement& statement, Statement& continuation) {
  if (statement.kind != "if") return false;
  const bool yes_continues = falls_through(statement.body);
  const bool no_continues = falls_through(statement.alternative);
  if (yes_continues == no_continues) return false;
  auto& continuing = yes_continues ? statement.body : statement.alternative;
  if (continuing.empty()) return false;

  // The surviving arm executes only when the guard did not complete the
  // constructor. Keep its lexical block: bindings and TDZs must not become
  // visible in the following constructor statements.
  continuation.kind = "block";
  continuation.body = std::move(continuing);
  if (yes_continues) {
    statement.body = std::move(statement.alternative);
    statement.value = Expression{"unary", "!", {std::move(statement.value)}, "bool"};
  }
  statement.alternative.clear();
  return true;
}
}
void split_constructor_continuations(std::vector<Statement>& body) {
  std::vector<Statement> expanded;
  expanded.reserve(body.size());
  for (auto& statement : body) {
    Statement continuation;
    const bool separated = split(statement, continuation);
    expanded.push_back(std::move(statement));
    if (separated) expanded.push_back(std::move(continuation));
  }
  body = std::move(expanded);
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
