// @koichiro
#include "classes.hpp"
#include "class_initialization_exits.hpp"

namespace source_frontend {
bool constructor_abandoned_initialization(const Statement& statement,
                                          const std::set<std::string>& initialized,
                                          const std::set<std::string>& locals,
                                          std::set<std::string>& written) {
  if (statement.kind != "if" || !statement.alternative.empty() ||
      !throws_only(statement.body)) return false;
  Statement block; block.kind = "block"; block.body = statement.body;
  ConstructorInitialization abandoned;
  if (!extract_constructor_leaf_initialization(block, abandoned, initialized, true, locals)) return false;
  // Fresh values unwind inside the guard. Only writes to incoming field
  // parameters must remain visible to the enclosing handler after the throw.
  for (const auto& field : abandoned.fields)
    if (initialized.count(field)) written.insert(field);
  return true;
}
}

// @koichiro
// @spatial
// @initcheck
