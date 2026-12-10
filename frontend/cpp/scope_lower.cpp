// @koichiro
#include "syntax.hpp"

namespace source_frontend {
Statement lower_scoped_initializer(std::vector<Statement> initializer, Statement statement) {
  if (initializer.empty()) return statement;
  initializer.push_back(statement);
  Statement scope; scope.kind = "block"; scope.body = initializer;
  return scope;
}
}

// @spatial
// @initcheck
